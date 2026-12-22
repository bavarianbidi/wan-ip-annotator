package fritz

import (
	"github.com/bavarianbidi/wan-ip-annotator/internal/metrics"
	"github.com/nitram509/gofritz/pkg/soap"
	"github.com/nitram509/gofritz/pkg/tr064/gateway"
	"github.com/nitram509/gofritz/pkg/tr064model"
)

// fritzGatewayClient implements FritzGatewayClient
var _ FritzGatewayClient = (*fritzGatewayClient)(nil)

type fritzGatewayClient struct {
	session *soap.SoapSession
}

func NewFritzGatewayClient(host, username, password string) FritzGatewayClient {
	soapSession := soap.NewSession(host, username, password)
	return &fritzGatewayClient{
		session: soapSession,
	}
}

func (f *fritzGatewayClient) GetAppRemoteInfo() (tr064model.GetAppRemoteInfoResponse, error) {
	metrics.TotalFritzBoxCalls.WithLabelValues("GetAppRemoteInfo").Inc()
	gatewayInfo, err := gateway.GetAppRemoteInfo(f.session)
	if err != nil {
		metrics.FritzBoxCallErrors.WithLabelValues("GetAppRemoteInfo").Inc()
		return tr064model.GetAppRemoteInfoResponse{}, err
	}
	return gatewayInfo, nil
}
