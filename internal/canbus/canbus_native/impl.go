package canbus_native

import (
	"errors"
	"log"
	"syscall"
	"time"

	"github.com/go-daq/canbus"
)

//////////////////////////////////////////////////////////////////////////////

type CanbusnativeData struct {
	sock       *canbus.Socket
	bound      bool
	listenOnly bool
}

func New() (*CanbusnativeData, error) {
	log.Print("Canbus native starting")

	sock, err := canbus.New()

	cs := CanbusnativeData{sock: sock, listenOnly: false, bound: false}

	return &cs, err

}

func (cs *CanbusnativeData) BindDefault() error {

	return cs.Bind("can0")
}

func (cs *CanbusnativeData) SetListenOnly(listenOnly bool) {
	cs.listenOnly = listenOnly

}

func (cs *CanbusnativeData) Init(meta any) error {
	// not implemented for native
	return nil
}

func (cs *CanbusnativeData) Bind(name string) error {

	if cs.sock == nil {
		return errors.New("CanbusnativeData sock not valid")
	}
	err := cs.sock.Bind(name)
	if err == nil {
		cs.bound = true
	}
	return err
}

func (cs *CanbusnativeData) Close() {
	if cs.sock != nil {
		cs.sock.Close()
	}
}

func (cs *CanbusnativeData) SetRecvTimeout(d time.Duration) error {
	if cs.sock == nil {
		return errors.New("CanbusnativeData sock not valid")
	}
	return cs.sock.SetRecvTimeout(d)
}

func (cs CanbusnativeData) Recv() (canbus.Frame, error) {

	if !cs.bound {
		return canbus.Frame{}, errors.New("cannot recv from unbound native")
	}
	if cs.sock != nil {
		frame, err := cs.sock.Recv()
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) {
				// it's a recv timeout, play nice
				return canbus.Frame{}, canbus.ErrReceiveTimeout
			}
			log.Print("Error receiving from native socket: ", err.Error())
		}
		return frame, err
	}

	return canbus.Frame{}, errors.New("cannot recv, no socket")

}

func (cs *CanbusnativeData) Send(msg canbus.Frame) error {

	if !cs.bound {
		return errors.New("cannot send to unbound native")
	}
	if cs.listenOnly {
		return errors.New("cannot send in listen-only mode")
	}

	if cs.sock != nil {
		_, err := cs.sock.Send(msg)
		return err
	}

	return errors.New("sock nil")

}

// =====================================================================

type canbusnativeVirtual struct {
	// inherit native
	CanbusnativeData
}

// with overrides
func (cs *canbusnativeVirtual) BindDefault() error {

	return cs.Bind("vcan0")
}

func NewVirtual() (*canbusnativeVirtual, error) {

	cs, err := New()

	if err != nil {
		return nil, err
	}

	csv := canbusnativeVirtual{CanbusnativeData{sock: cs.sock}}

	return &csv, err

}
