package fritz

import "github.com/nitram509/gofritz/pkg/tr064model"

type FritzGatewayClient interface {
	GetAppRemoteInfo() (tr064model.GetAppRemoteInfoResponse, error)
}
