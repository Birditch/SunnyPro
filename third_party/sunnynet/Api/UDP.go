package api

import (
	"github.com/qtgolang/SunnyNet/src/processdrv/sunnynetudp"
)

func SetUdpData(MessageId int, data []byte) bool {
	return sunnynetudp.SetMessage(MessageId, data)
}
func GetUdpData(MessageId int) []byte {
	return sunnynetudp.GetMessage(MessageId)
}

func UdpSendToServer(tid int, data []byte) bool {
	obj := sunnynetudp.GetUDPItem(int64(tid))
	if obj != nil {
		return obj.ToServer(data)
	}
	return false
}
func UdpSendToClient(tid int, data []byte) bool {
	obj := sunnynetudp.GetUDPItem(int64(tid))
	if obj != nil {
		return obj.ToClient(data)
	}
	return false
}
