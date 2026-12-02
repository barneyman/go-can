package canbus_null

import (
	"log"
	"time"

	"github.com/go-daq/canbus"
)

//////////////////////////////////////////////////////////////////////////////

type CanbusnullData struct {
}

func New() (*CanbusnullData, error) {

	log.Print("Canbus null starting")

	cs := CanbusnullData{}

	return &cs, nil

}

func (cs *CanbusnullData) SetListenOnly(listenOnly bool) {
}

func (cs *CanbusnullData) Init(meta any) error {
	// not implemented for null
	return nil
}

func (cs CanbusnullData) BindDefault() error {

	return nil
}

func (cs CanbusnullData) Bind(name string) error {

	return nil
}

func (cs CanbusnullData) Close() {

}

func (cs *CanbusnullData) SetRecvTimeout(d time.Duration) error {
	// do nothing, this is a null interface
	return nil
}

func (cs CanbusnullData) Recv() (canbus.Frame, error) {

	return canbus.Frame{}, nil

}

func (cs *CanbusnullData) Send(msg canbus.Frame) error {
	log.Print("Send not implemented in null")
	return nil

}
