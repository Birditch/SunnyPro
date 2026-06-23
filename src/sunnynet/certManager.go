package sunnynet

import (
	"crypto/x509"
	"SunnyPro/src/http/certificate"
	"SunnyPro/src/http/certreq"
	"SunnyPro/src/crypto/tls"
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
	certreq.Lock.Lock()
	defer certreq.Lock.Unlock()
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
		c := &certreq.CertificateRequestManager{Rules: Rules}
		c.AddClientCAs(ClientCAs)
		certreq.Map[certreq.ParsingHost(host)] = c
		return true
	}
	if ca == "" && key == "" && cart == "" {
		return false
	}
	c := &certreq.CertificateRequestManager{Rules: Rules}
	if c.Load(ca, key) {
		c.AddClientCAs(ClientCAs)
		certreq.Map[certreq.ParsingHost(host)] = c
		return true
	}
	if len(Cert.Cert) > 1 {
		if c.Load(Cert.Cert, Cert.Cert) {
			certreq.Map[certreq.ParsingHost(host)] = c
			return true
		}
	}
	return false
}

// DelHttpCertificate 删除指定Host使用指定证书
func (s *Sunny) DelHttpCertificate(host string) {
	certreq.Lock.Lock()
	delete(certreq.Map, certreq.ParsingHost(host))
	certreq.Lock.Unlock()
}
