//go:build darwin

package main

/*
#include <stdlib.h>
*/
import "C"

//export goValidateSubscriptionDarwin
func goValidateSubscriptionDarwin(rawServer, rawTopic *C.char, outServer, outTopic, outErr **C.char) C.int {
	server, err := NormalizeServerURL(C.GoString(rawServer))
	if err != nil {
		*outErr = C.CString(err.Error())
		return 0
	}
	topic, err := ValidateTopic(C.GoString(rawTopic))
	if err != nil {
		*outErr = C.CString(err.Error())
		return 0
	}
	*outServer = C.CString(server)
	*outTopic = C.CString(topic)
	return 1
}
