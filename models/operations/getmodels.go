package operations

import (
	"github.com/melaralabs/melara-go/models/components"
)

type GetModelsResponse struct {
	Result components.ModelsListResponse
}

func (g *GetModelsResponse) GetResult() components.ModelsListResponse {
	if g == nil {
		return components.ModelsListResponse{}
	}
	return g.Result
}
