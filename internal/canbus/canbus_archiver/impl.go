package canbus_archiver

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/go-daq/canbus"
	"github.com/google/uuid"
)

type Canbusnativearchiver_Data struct {
	handle            *os.File
	encoder           *gob.Encoder
	startAt, lastSend time.Time
	dataDir           string
}

type TimeStampedFrame struct {
	Offset time.Duration
	Frame  canbus.Frame
}

func New() (*Canbusnativearchiver_Data, error) {
	log.Print("Canbus native archiver starting")

	return &Canbusnativearchiver_Data{}, nil

}

func (cs *Canbusnativearchiver_Data) Init(meta any) error {
	if path, ok := meta.(string); ok {
		// see if it exists or we can create it
		if _, err := os.Stat(path); os.IsNotExist(err) {
			err := os.MkdirAll(path, 0755)
			if err != nil {
				log.Printf("Failed to create data directory: %s", path)
				return err
			}
		}
		cs.dataDir = path
		return nil
	}
	return errors.New("invalid meta for archiver")
}

func (cs *Canbusnativearchiver_Data) SetListenOnly(listenOnly bool) {
	// do nothing, this is a write-only archive
}

func (cs *Canbusnativearchiver_Data) BindDefault() error {

	newuuid := uuid.New()
	// robustly generate a unique filename within the data directory
	filename := filepath.Join(cs.dataDir, newuuid.String()+".can")

	log.Printf("Logging to %s\r", filename)

	return cs.Bind(filename)

}

func (cs *Canbusnativearchiver_Data) Bind(name string) error {

	handle, err := os.Create(name)
	if err == nil {
		cs.handle = handle

		cs.encoder = gob.NewEncoder(cs.handle)

		// got to watch for time slew underneath me
		cs.startAt = time.Now()
		cs.lastSend = time.Now()
	}
	return err
}

func (cs *Canbusnativearchiver_Data) Close() {
	cs.handle.Close()
}

func (cs *Canbusnativearchiver_Data) SetRecvTimeout(d time.Duration) error {
	// do nothing, this is a write-only archive
	return nil
}

func (cs *Canbusnativearchiver_Data) Recv() (canbus.Frame, error) {
	return canbus.Frame{}, errors.New("not implemented")
}

func EncodeFrameToHexBytes(data any) ([]byte, error) {

	var buf bytes.Buffer

	encoder := gob.NewEncoder(&buf)
	err := encoder.Encode(data)
	if err != nil {
		return nil, err
	}
	rawBytes := buf.Bytes()
	hexBytes := make([]byte, hex.EncodedLen(len(rawBytes)))
	hex.Encode(hexBytes, rawBytes)

	return hexBytes, nil
}

func DecodeHexBytesToFrame(hexBytes []byte, data any) error {

	rawBytes := make([]byte, hex.DecodedLen(len(hexBytes)))
	_, err := hex.Decode(rawBytes, hexBytes)
	if err != nil {
		return err
	}

	buf := bytes.NewBuffer(rawBytes)
	decoder := gob.NewDecoder(buf)
	err = decoder.Decode(data)
	if err != nil {
		return err
	}

	return nil
}

func (cs *Canbusnativearchiver_Data) Send(msg canbus.Frame) error {

	if cs.handle == nil {
		return errors.New("archive not bound")
	}

	thisOffset := time.Since(cs.lastSend)

	tsf := TimeStampedFrame{Offset: thisOffset, Frame: msg}
	err := cs.encoder.Encode(&tsf)

	cs.lastSend = time.Now()

	return err

}
