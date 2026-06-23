//go:build !darwin && !linux
// +build !darwin,!linux

package tunpublic

func GetGatewayByDefault() (string, string) {
	panic("implement me:!darwin,!linux")
}
