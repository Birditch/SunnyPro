//go:build mini
// +build mini

package resource

import (
	_ "embed"
	"io"
)

//go:embed CertInstallDocument.html
var FrontendIndex []byte

func ReadVueFile(name string) ([]byte, error) {
	return nil, io.EOF
}

//go:embed Cert.html
var Cert []byte
