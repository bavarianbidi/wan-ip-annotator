package fritz

import "github.com/nitram509/gofritz/pkg/tr064model"

//go:generate go run go.uber.org/mock/mockgen -destination mock/fritz_gateway_client.go -package mock github.com/bavarianbidi/wan-ip-annotator/internal/client/fritz FritzGatewayClient

type FritzGatewayClient interface {
	GetAppRemoteInfo() (tr064model.GetAppRemoteInfoResponse, error)
}
