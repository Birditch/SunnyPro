package api

import (
	"crypto/x509"
	"github.com/qtgolang/SunnyNet/src/certificate"
	"github.com/qtgolang/SunnyNet/src/httpcertificate"
)

// AddHttpCertificate 创建 Http证书管理器 对象 实现指定Host使用指定证书
func AddHttpCertificate(host string, CertManagerId int, Rules uint8) bool {
	httpcertificate.Lock.Lock()
	defer httpcertificate.Lock.Unlock()
	w := certificate.LoadCertificateContext(CertManagerId)
	if w == nil {
		return false
	}
	ca := w.ExportCA()
	key := w.ExportKEY()
	cart := w.Cert
	var ClientCAs *x509.CertPool
	if w.Tls != nil {
		if w.Tls.ClientCAs != nil {
			ClientCAs = w.Tls.ClientCAs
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
	if len(w.Cert) > 1 {
		if c.Load(w.Cert, w.Cert) {
			httpcertificate.Map[httpcertificate.ParsingHost(host)] = c
			return true
		}
	}
	return false
}

// DelHttpCertificate 删除 Http证书管理器 对象
func DelHttpCertificate(host string) {
	httpcertificate.Lock.Lock()
	delete(httpcertificate.Map, httpcertificate.ParsingHost(host))
	httpcertificate.Lock.Unlock()
}
