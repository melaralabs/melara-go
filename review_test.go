package melara_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
)

func TestTheLocalShellToolRoundTripsInEveryToolList(t *testing.T) {
	const tool = `{"type":"local_shell"}`
	for _, union := range []any{
		&components.ResponsesRequestToolUnion{}, &components.OpenResponsesResultToolUnion{},
		&components.AdditionalToolsItemToolUnion{}, &components.ToolSearchOutputItemToolUnion{},
	} {
		if err := json.Unmarshal([]byte(tool), union); err != nil {
			t.Errorf("%T: %v", union, err)
			continue
		}
		if out, err := json.Marshal(union); err != nil || string(out) != tool {
			t.Errorf("%T sent %s, %v", union, out, err)
		}
	}
}

func TestModelListingHasNoPagingOrFilters(t *testing.T) {
	if _, found := reflect.TypeOf(operations.GetModelsResponse{}).FieldByName("Next"); found {
		t.Error("the response still pages, which the gateway does not")
	}
	if list, _ := reflect.TypeOf(&melara.Models{}).MethodByName("List"); list.Type.NumIn() != 3 {
		t.Error("the call still takes filters the gateway ignores")
	}
}

func TestAFileNameCannotBreakTheUploadForm(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	_, _ = g.client().STT.CreateTranscriptionMultipart(context.Background(),
		operations.CreateAudioTranscriptionsMultipartRequest{Model: "m", File: &operations.CreateAudioTranscriptionsMultipartFile{
			FileName: "a\"; x=\"\\\r\nInjected: 1.wav", Content: []byte("audio")}})
	form := g.requests()[0].body
	want := `filename="a%22; x=%22\\%0D%0AInjected: 1.wav"` + "\r\n"
	if !strings.Contains(form, want) || strings.Contains(form, "\r\nInjected") {
		t.Errorf("form = %q", form)
	}
}

func TestAFinalCodeNamedInsideDetailIsNotResent(t *testing.T) {
	g := newGateway(t, answer{status: 502,
		body: `{"detail":{"error":{"code":"502","message":"upstream gave 'invalid_response'"}}}`})
	_ = generateImage(g.client())
	if got := len(g.requests()); got != 1 {
		t.Errorf("attempts = %d", got)
	}
}

func TestResponsesRequestsStillSayNotToStore(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	_, _ = g.client().Responses.Send(context.Background(), components.ResponsesRequest{})
	if body := g.requests()[0].body; !strings.Contains(body, `"store":false`) {
		t.Errorf("body = %s", body)
	}
}
