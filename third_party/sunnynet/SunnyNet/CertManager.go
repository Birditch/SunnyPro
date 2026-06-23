package sunnynet

import (
	"crypto/x509"
	"github.com/qtgolang/SunnyNet/src/certificate"
	"github.com/qtgolang/SunnyNet/src/httpcertificate"
	"github.com/qtgolang/SunnyNet/src/crypto/tls"
)

const (
	//HTTPCertRules_Request 仅发送使用
	HTTPCertRules_Request = 1
	//HTTPCertRules_ResponseAndRequest 发送和解析都使用
	HTTPCertRules_ResponseAndRequest = 2
	//HTTPCertRules_Response 仅解析使用
	HTTPCertRules_Response = 3
)

func NewCertManager() *certificate.CertManager {
	temp := &certificate.CertManager{Tls: &tls.Config{}}
	temp.SetInsecureSkipVerify(true)
	return temp
}

// AddHttpCertificate 指定Host使用指定证书
func (s *Sunny) AddHttpCertificate(host string, Cert *certificate.CertManager, Rules uint8) bool {
	httpcertificate.Lock.Lock()
	defer httpcertificate.Lock.Unlock()
	if Cert == nil {
		return false
	}
	ca := Cert.ExportCA()
	key := Cert.ExportKEY()
	cart := Cert.Cert
	var ClientCAs *x509.CertPool
	if Cert.Tls != nil {
		if Cert.Tls.ClientCAs != nil {
			ClientCAs = Cert.Tls.ClientCAs
		}
	}
	if (ca == "" || key == "") && cart == "" && ClientCAs != nil {
		c := &httpcertificate.CertificateRequestManager{Rules: Rules}
		c.AddClientCAs(ClientCAs)
		httpcertificate.Map[httpcertificate.ParsingHost(host)] = c
		return true
	}
	if ca == "" && key == "" && cart == "" {
		return false
	}
	c := &httpcertificate.CertificateRequestManager{Rules: Rules}
	if c.Load(ca, key) {
		c.AddClientCAs(ClientCAs)
		httpcertificate.Map[httpcertificate.ParsingHost(host)] = c
		return true
	}
	if len(Cert.Cert) > 1 {
		if c.Load(Cert.Cert, Cert.Cert) {
			httpcertificate.Map[httpcertificate.ParsingHost(host)] = c
			return true
		}
	}
	return false
}

// DelHttpCertificate 删除指定Host使用指定证书
func (s *Sunny) DelHttpCertificate(host string) {
	httpcertificate.Lock.Lock()
	delete(httpcertificate.Map, httpcertificate.ParsingHost(host))
	httpcertificate.Lock.Unlock()
}
