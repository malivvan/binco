package binco_test

import (
	"errors"
	"testing"

	"github.com/malivvan/binco"
)

type shortCodec struct{}

func (shortCodec) Marshal(int, []byte) int            { return 1 }
func (shortCodec) Unmarshal([]byte) (int, int, error) { return 0, 1, nil }
func (shortCodec) Size(int) int                       { return 2 }
func (shortCodec) Skip([]byte) (int, error)           { return 1, nil }

type shortMarshallerContract struct{}

func (shortMarshallerContract) MarshalBinco(bs []byte) int { return 1 }
func (shortMarshallerContract) SizeBinco() int             { return 2 }

func TestConvenienceEncodersRejectWrongSize(t *testing.T) {
	cases := map[string]func(){
		"Encode":  func() { binco.Encode(shortCodec{}, 1) },
		"Marshal": func() { binco.Marshal(shortMarshallerContract{}) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if err, ok := recover().(error); !ok || !errors.Is(err, binco.ErrWrongSize) {
					t.Fatalf("panic = %v, want ErrWrongSize", recover())
				}
			}()
			fn()
		})
	}
}
