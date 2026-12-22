package shootout

import (
	"bytes"
	"io"
	"reflect"
	"testing"

	"github.com/itsmontoya/messagepack"
	shamaton "github.com/shamaton/msgpack/v2"
	"github.com/tinylib/msgp/msgp"
	"github.com/ugorji/go/codec"
	vmihailenco "github.com/vmihailenco/msgpack/v5"
)

type opaqueWriter struct {
	w io.Writer
	n int64
}

func (o *opaqueWriter) Write(p []byte) (n int, err error) {
	n, err = o.w.Write(p)
	o.n += int64(n)
	return n, err
}

type opaqueReader struct {
	r io.Reader
}

func (o opaqueReader) Read(p []byte) (n int, err error) {
	return o.r.Read(p)
}

func newUgorjiHandle() (out *codec.MsgpackHandle) {
	var h codec.MsgpackHandle
	h.RawToString = true
	return &h
}

func encodeItsmontoya(v any) (wire []byte, err error) {
	var (
		buf bytes.Buffer
		enc = messagepack.NewEncoder(&buf)
	)

	if err = enc.Encode(v); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func decodeItsmontoya(wire []byte, dst any) (err error) {
	var dec = messagepack.NewDecoder(bytes.NewReader(wire))
	return dec.Decode(dst)
}

func encodeVmihailenco(v any) (wire []byte, err error) {
	var (
		buf bytes.Buffer
		enc = vmihailenco.NewEncoder(&buf)
	)

	if err = enc.Encode(v); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func decodeVmihailenco(wire []byte, dst any) (err error) {
	var dec = vmihailenco.NewDecoder(bytes.NewReader(wire))
	return dec.Decode(dst)
}

func encodeUgorji(h *codec.MsgpackHandle, v any) (wire []byte, err error) {
	var enc = codec.NewEncoderBytes(&wire, h)
	if err = enc.Encode(v); err != nil {
		return nil, err
	}

	return wire, nil
}

func decodeUgorji(h *codec.MsgpackHandle, wire []byte, dst any) (err error) {
	var dec = codec.NewDecoderBytes(wire, h)
	return dec.Decode(dst)
}

func normalizeAnyMap(src map[string]any) (out map[string]any) {
	out = make(map[string]any, len(src))
	for k, v := range src {
		switch n := v.(type) {
		case int:
			out[k] = int64(n)
		case int8:
			out[k] = int64(n)
		case int16:
			out[k] = int64(n)
		case int32:
			out[k] = int64(n)
		case int64:
			out[k] = n
		case uint:
			out[k] = int64(n)
		case uint8:
			out[k] = int64(n)
		case uint16:
			out[k] = int64(n)
		case uint32:
			out[k] = int64(n)
		case uint64:
			out[k] = int64(n)
		case []byte:
			out[k] = string(n)
		default:
			out[k] = v
		}
	}

	return out
}

func TestSmallStructCrossCodec(t *testing.T) {
	var (
		src     = makeSmallStructFixture()
		typed   = SmallStructTyped(src)
		h       = newUgorjiHandle()
		encoded = make(map[string][]byte)
		err     error
	)

	if encoded["itsmontoya_Reflect"], err = encodeItsmontoya(&src); err != nil {
		t.Fatalf("itsmontoya_Reflect encode: %v", err)
	}

	if encoded["itsmontoya_Typed"], err = encodeItsmontoya(&typed); err != nil {
		t.Fatalf("itsmontoya_Typed encode: %v", err)
	}

	if encoded["vmihailenco"], err = encodeVmihailenco(&src); err != nil {
		t.Fatalf("vmihailenco encode: %v", err)
	}

	if encoded["shamaton"], err = shamaton.Marshal(&src); err != nil {
		t.Fatalf("shamaton encode: %v", err)
	}

	if encoded["ugorji"], err = encodeUgorji(h, &src); err != nil {
		t.Fatalf("ugorji encode: %v", err)
	}

	if encoded["tinylib_Msgp"], err = src.MarshalMsg(nil); err != nil {
		t.Fatalf("tinylib_Msgp encode: %v", err)
	}

	for encName, wire := range encoded {
		t.Run("from_"+encName, func(t *testing.T) {
			var (
				got      SmallStruct
				gotTyped SmallStructTyped
				rem      []byte
				err      error
			)

			if err = decodeItsmontoya(wire, &got); err != nil || got != src {
				t.Fatalf("itsmontoya_Reflect decode mismatch: got=%+v err=%v", got, err)
			}

			if err = decodeItsmontoya(wire, &gotTyped); err != nil || SmallStruct(gotTyped) != src {
				t.Fatalf("itsmontoya_Typed decode mismatch: got=%+v err=%v", gotTyped, err)
			}

			got = SmallStruct{}
			if err = decodeVmihailenco(wire, &got); err != nil || got != src {
				t.Fatalf("vmihailenco decode mismatch: got=%+v err=%v", got, err)
			}

			got = SmallStruct{}
			if err = shamaton.Unmarshal(wire, &got); err != nil || got != src {
				t.Fatalf("shamaton decode mismatch: got=%+v err=%v", got, err)
			}

			got = SmallStruct{}
			if err = decodeUgorji(h, wire, &got); err != nil || got != src {
				t.Fatalf("ugorji decode mismatch: got=%+v err=%v", got, err)
			}

			got = SmallStruct{}
			if rem, err = got.UnmarshalMsg(wire); err != nil || len(rem) != 0 || got != src {
				t.Fatalf("tinylib_Msgp decode mismatch: got=%+v rem=%d err=%v", got, len(rem), err)
			}
		})
	}
}

func TestDomainStructCrossCodec(t *testing.T) {
	var (
		src     = makeDomainStructFixture()
		typed   = DomainStructTyped(src)
		h       = newUgorjiHandle()
		encoded = make(map[string][]byte)
		err     error
	)

	if encoded["itsmontoya_Reflect"], err = encodeItsmontoya(&src); err != nil {
		t.Fatalf("itsmontoya_Reflect encode: %v", err)
	}

	if encoded["itsmontoya_Typed"], err = encodeItsmontoya(&typed); err != nil {
		t.Fatalf("itsmontoya_Typed encode: %v", err)
	}

	if encoded["vmihailenco"], err = encodeVmihailenco(&src); err != nil {
		t.Fatalf("vmihailenco encode: %v", err)
	}

	if encoded["shamaton"], err = shamaton.Marshal(&src); err != nil {
		t.Fatalf("shamaton encode: %v", err)
	}

	if encoded["ugorji"], err = encodeUgorji(h, &src); err != nil {
		t.Fatalf("ugorji encode: %v", err)
	}

	if encoded["tinylib_Msgp"], err = src.MarshalMsg(nil); err != nil {
		t.Fatalf("tinylib_Msgp encode: %v", err)
	}

	for encName, wire := range encoded {
		t.Run("from_"+encName, func(t *testing.T) {
			var (
				got      DomainStruct
				gotTyped DomainStructTyped
				rem      []byte
				err      error
			)

			if err = decodeItsmontoya(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("itsmontoya_Reflect decode mismatch: got=%+v err=%v", got, err)
			}

			if err = decodeItsmontoya(wire, &gotTyped); err != nil || !reflect.DeepEqual(DomainStruct(gotTyped), src) {
				t.Fatalf("itsmontoya_Typed decode mismatch: got=%+v err=%v", gotTyped, err)
			}

			got = DomainStruct{}
			if err = decodeVmihailenco(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("vmihailenco decode mismatch: got=%+v err=%v", got, err)
			}

			got = DomainStruct{}
			if err = shamaton.Unmarshal(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("shamaton decode mismatch: got=%+v err=%v", got, err)
			}

			got = DomainStruct{}
			if err = decodeUgorji(h, wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("ugorji decode mismatch: got=%+v err=%v", got, err)
			}

			got = DomainStruct{}
			if rem, err = got.UnmarshalMsg(wire); err != nil || len(rem) != 0 || !reflect.DeepEqual(got, src) {
				t.Fatalf("tinylib_Msgp decode mismatch: got=%+v rem=%d err=%v", got, len(rem), err)
			}
		})
	}
}

func TestCollectionsCrossCodec(t *testing.T) {
	var h = newUgorjiHandle()

	t.Run("SliceInt64", func(t *testing.T) {
		var (
			src   = makeSliceInt64Fixture()
			wires = make(map[string][]byte)
			err   error
		)

		if wires["itsmontoya"], err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		if wires["vmihailenco"], err = encodeVmihailenco(src); err != nil {
			t.Fatal(err)
		}

		if wires["shamaton"], err = shamaton.Marshal(src); err != nil {
			t.Fatal(err)
		}

		if wires["ugorji"], err = encodeUgorji(h, src); err != nil {
			t.Fatal(err)
		}

		wires["tinylib_Msgp"] = marshalSliceInt64Msgp(nil, src)

		for name, wire := range wires {
			var got []int64
			if err = decodeItsmontoya(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> itsmontoya: err=%v", name, err)
			}

			got = nil
			if err = decodeVmihailenco(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> vmihailenco: err=%v", name, err)
			}

			got = nil
			if err = shamaton.Unmarshal(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> shamaton: err=%v", name, err)
			}

			got = nil
			if err = decodeUgorji(h, wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> ugorji: err=%v", name, err)
			}

			got = nil
			if err = unmarshalSliceInt64Msgp(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> tinylib_Msgp: err=%v", name, err)
			}
		}
	})

	t.Run("SliceString", func(t *testing.T) {
		var (
			src   = makeSliceStringFixture()
			wires = make(map[string][]byte)
			err   error
		)

		if wires["itsmontoya"], err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		if wires["vmihailenco"], err = encodeVmihailenco(src); err != nil {
			t.Fatal(err)
		}

		if wires["shamaton"], err = shamaton.Marshal(src); err != nil {
			t.Fatal(err)
		}

		if wires["ugorji"], err = encodeUgorji(h, src); err != nil {
			t.Fatal(err)
		}

		wires["tinylib_Msgp"] = marshalSliceStringMsgp(nil, src)

		for name, wire := range wires {
			var got []string
			if err = decodeItsmontoya(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> itsmontoya: err=%v", name, err)
			}

			got = nil
			if err = decodeVmihailenco(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> vmihailenco: err=%v", name, err)
			}

			got = nil
			if err = shamaton.Unmarshal(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> shamaton: err=%v", name, err)
			}

			got = nil
			if err = decodeUgorji(h, wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> ugorji: err=%v", name, err)
			}

			got = nil
			if err = unmarshalSliceStringMsgp(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> tinylib_Msgp: err=%v", name, err)
			}
		}
	})

	t.Run("MapStringInt64", func(t *testing.T) {
		var (
			src   = makeMapStringInt64Fixture()
			wires = make(map[string][]byte)
			err   error
		)

		if wires["itsmontoya"], err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		if wires["vmihailenco"], err = encodeVmihailenco(src); err != nil {
			t.Fatal(err)
		}

		if wires["shamaton"], err = shamaton.Marshal(src); err != nil {
			t.Fatal(err)
		}

		if wires["ugorji"], err = encodeUgorji(h, src); err != nil {
			t.Fatal(err)
		}

		wires["tinylib_Msgp"] = marshalMapStringInt64Msgp(nil, src)

		for name, wire := range wires {
			var got = make(map[string]int64)
			if err = decodeItsmontoya(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> itsmontoya: err=%v", name, err)
			}

			got = make(map[string]int64)
			if err = decodeVmihailenco(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> vmihailenco: err=%v", name, err)
			}

			got = make(map[string]int64)
			if err = shamaton.Unmarshal(wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> shamaton: err=%v", name, err)
			}

			got = make(map[string]int64)
			if err = decodeUgorji(h, wire, &got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> ugorji: err=%v", name, err)
			}

			got = make(map[string]int64)
			if err = unmarshalMapStringInt64Msgp(wire, got); err != nil || !reflect.DeepEqual(got, src) {
				t.Fatalf("%s -> tinylib_Msgp: err=%v", name, err)
			}
		}
	})

	t.Run("MapStringAny", func(t *testing.T) {
		var (
			src   = makeMapStringAnyFixture()
			want  = normalizeAnyMap(src)
			wires = make(map[string][]byte)
			err   error
		)

		if wires["itsmontoya"], err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		if wires["vmihailenco"], err = encodeVmihailenco(src); err != nil {
			t.Fatal(err)
		}

		if wires["shamaton"], err = shamaton.Marshal(src); err != nil {
			t.Fatal(err)
		}

		if wires["ugorji"], err = encodeUgorji(h, src); err != nil {
			t.Fatal(err)
		}

		if wires["tinylib_Msgp"], err = marshalMapStringAnyMsgp(nil, src); err != nil {
			t.Fatal(err)
		}

		for name, wire := range wires {
			var got = make(map[string]any)
			if err = decodeItsmontoya(wire, &got); err != nil || !reflect.DeepEqual(normalizeAnyMap(got), want) {
				t.Fatalf("%s -> itsmontoya: got=%+v err=%v", name, got, err)
			}

			got = make(map[string]any)
			if err = decodeVmihailenco(wire, &got); err != nil || !reflect.DeepEqual(normalizeAnyMap(got), want) {
				t.Fatalf("%s -> vmihailenco: got=%+v err=%v", name, got, err)
			}

			got = make(map[string]any)
			if err = shamaton.Unmarshal(wire, &got); err != nil || !reflect.DeepEqual(normalizeAnyMap(got), want) {
				t.Fatalf("%s -> shamaton: got=%+v err=%v", name, got, err)
			}

			got = make(map[string]any)
			if err = decodeUgorji(h, wire, &got); err != nil || !reflect.DeepEqual(normalizeAnyMap(got), want) {
				t.Fatalf("%s -> ugorji: got=%+v err=%v", name, got, err)
			}

			got = make(map[string]any)
			if err = unmarshalMapStringAnyMsgp(wire, &got); err != nil || !reflect.DeepEqual(normalizeAnyMap(got), want) {
				t.Fatalf("%s -> tinylib_Msgp: got=%+v err=%v", name, got, err)
			}
		}
	})
}

func TestStreamDomainStruct(t *testing.T) {
	var (
		src   = makeDomainStructFixture()
		typed = DomainStructTyped(src)
		h     = newUgorjiHandle()
		wires = make(map[string][]byte)
		err   error
	)

	t.Run("encode_itsmontoya_Reflect", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = messagepack.NewEncoder(&opaqueWriter{w: &buf})
			err error
		)

		if err = enc.Encode(&src); err != nil {
			t.Fatal(err)
		}

		wires["itsmontoya_Reflect"] = buf.Bytes()
	})

	t.Run("encode_itsmontoya_Typed", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = messagepack.NewEncoder(&opaqueWriter{w: &buf})
			err error
		)

		if err = enc.Encode(&typed); err != nil {
			t.Fatal(err)
		}

		wires["itsmontoya_Typed"] = buf.Bytes()
	})

	t.Run("encode_vmihailenco", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = vmihailenco.NewEncoder(&opaqueWriter{w: &buf})
			err error
		)

		if err = enc.Encode(&src); err != nil {
			t.Fatal(err)
		}

		wires["vmihailenco"] = buf.Bytes()
	})

	t.Run("encode_shamaton_v2", func(t *testing.T) {
		var (
			buf bytes.Buffer
			ow  = &opaqueWriter{w: &buf}
			err error
		)

		if err = shamaton.MarshalWrite(ow, &src); err != nil {
			t.Fatal(err)
		}

		if int(ow.n) != buf.Len() {
			t.Fatalf("opaqueWriter count mismatch: got=%d want=%d", ow.n, buf.Len())
		}

		wires["shamaton_v2"] = buf.Bytes()
	})

	t.Run("encode_ugorji", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = codec.NewEncoder(&opaqueWriter{w: &buf}, h)
			err error
		)

		if err = enc.Encode(&src); err != nil {
			t.Fatal(err)
		}

		wires["ugorji"] = buf.Bytes()
	})

	t.Run("encode_tinylib_Msgp", func(t *testing.T) {
		var (
			buf bytes.Buffer
			mw  = msgp.NewWriter(&opaqueWriter{w: &buf})
			err error
		)

		if err = src.EncodeMsg(mw); err != nil {
			t.Fatal(err)
		}

		if err = mw.Flush(); err != nil {
			t.Fatal(err)
		}

		wires["tinylib_Msgp"] = buf.Bytes()
	})

	if err != nil {
		t.Fatal(err)
	}

	for encName, wire := range wires {
		t.Run("decode_from_"+encName, func(t *testing.T) {
			var (
				rd                 = bytes.NewReader(wire)
				or       io.Reader = opaqueReader{r: rd}
				decIts             = messagepack.NewDecoder(or)
				decVmi             = vmihailenco.NewDecoder(or)
				decUgo             = codec.NewDecoder(or, h)
				mr                 = msgp.NewReader(or)
				got      DomainStruct
				gotTyped DomainStructTyped
				err      error
			)

			for iter := 0; iter < 2; iter++ {
				rd.Reset(wire)
				if err = decIts.Decode(&got); err != nil || !reflect.DeepEqual(got, src) {
					t.Fatalf("iter %d itsmontoya_Reflect: got=%+v err=%v", iter, got, err)
				}

				rd.Reset(wire)
				if err = decIts.Decode(&gotTyped); err != nil || !reflect.DeepEqual(DomainStruct(gotTyped), src) {
					t.Fatalf("iter %d itsmontoya_Typed: got=%+v err=%v", iter, gotTyped, err)
				}

				rd.Reset(wire)
				if err = decVmi.Decode(&got); err != nil || !reflect.DeepEqual(got, src) {
					t.Fatalf("iter %d vmihailenco: got=%+v err=%v", iter, got, err)
				}

				rd.Reset(wire)
				if err = shamaton.UnmarshalRead(or, &got); err != nil || !reflect.DeepEqual(got, src) {
					t.Fatalf("iter %d shamaton_v2: got=%+v err=%v", iter, got, err)
				}

				rd.Reset(wire)
				if err = decUgo.Decode(&got); err != nil || !reflect.DeepEqual(got, src) {
					t.Fatalf("iter %d ugorji: got=%+v err=%v", iter, got, err)
				}

				rd.Reset(wire)
				mr.Reset(or)
				if err = got.DecodeMsg(mr); err != nil || !reflect.DeepEqual(got, src) {
					t.Fatalf("iter %d tinylib_Msgp: got=%+v err=%v", iter, got, err)
				}
			}
		})
	}
}

func TestDecodeReuseNoStaleEntries(t *testing.T) {
	var h = newUgorjiHandle()

	t.Run("SliceInt64", func(t *testing.T) {
		var (
			src  = makeSliceInt64Fixture()
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, decodeFn func(dst *[]int64) error) {
			t.Helper()
			var dst = make([]int64, len(src)+4)
			for i := range dst {
				dst[i] = 999999
			}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if len(dst) != len(src) || !reflect.DeepEqual(dst, src) {
					t.Fatalf("%s iter %d: len=%d want=%d mismatch", name, iter, len(dst), len(src))
				}
			}
		}

		check("itsmontoya", func(dst *[]int64) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", func(dst *[]int64) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", func(dst *[]int64) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", func(dst *[]int64) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", func(dst *[]int64) error {
			return unmarshalSliceInt64Msgp(wire, dst)
		})
	})

	t.Run("SliceString", func(t *testing.T) {
		var (
			src  = makeSliceStringFixture()
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, decodeFn func(dst *[]string) error) {
			t.Helper()
			var dst = make([]string, len(src)+4)
			for i := range dst {
				dst[i] = "stale"
			}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if len(dst) != len(src) || !reflect.DeepEqual(dst, src) {
					t.Fatalf("%s iter %d: len=%d want=%d mismatch", name, iter, len(dst), len(src))
				}
			}
		}

		check("itsmontoya", func(dst *[]string) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", func(dst *[]string) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", func(dst *[]string) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", func(dst *[]string) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", func(dst *[]string) error {
			return unmarshalSliceStringMsgp(wire, dst)
		})
	})

	t.Run("MapStringInt64", func(t *testing.T) {
		var (
			src  = makeMapStringInt64Fixture()
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, clearsMap bool, decodeFn func(dst *map[string]int64) error) {
			t.Helper()
			var dst = make(map[string]int64, len(src)+1)
			if clearsMap {
				dst["stale_key"] = -1
			}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if len(dst) != len(src) || !reflect.DeepEqual(dst, src) {
					t.Fatalf("%s iter %d: got=%+v want=%+v", name, iter, dst, src)
				}
			}
		}

		check("itsmontoya", true, func(dst *map[string]int64) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", false, func(dst *map[string]int64) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", false, func(dst *map[string]int64) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", false, func(dst *map[string]int64) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", true, func(dst *map[string]int64) error {
			return unmarshalMapStringInt64Msgp(wire, *dst)
		})
	})

	t.Run("MapStringAny", func(t *testing.T) {
		var (
			src  = makeMapStringAnyFixture()
			want = normalizeAnyMap(src)
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, clearsMap bool, decodeFn func(dst *map[string]any) error) {
			t.Helper()
			var dst = make(map[string]any, len(src)+1)
			if clearsMap {
				dst["stale_key"] = "old"
			}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if len(dst) != len(want) || !reflect.DeepEqual(normalizeAnyMap(dst), want) {
					t.Fatalf("%s iter %d: got=%+v want=%+v", name, iter, dst, want)
				}
			}
		}

		check("itsmontoya", true, func(dst *map[string]any) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", true, func(dst *map[string]any) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", false, func(dst *map[string]any) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", false, func(dst *map[string]any) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", true, func(dst *map[string]any) error {
			return unmarshalMapStringAnyMsgp(wire, dst)
		})
	})

	t.Run("DomainStruct", func(t *testing.T) {
		var (
			src  = makeDomainStructFixture()
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(&src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, decodeFn func(dst *DomainStruct) error) {
			t.Helper()
			var dst = DomainStruct{
				Tags: []string{"stale-1", "stale-2", "stale-3", "stale-4", "stale-5", "stale-6"},
			}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if !reflect.DeepEqual(dst, src) {
					t.Fatalf("%s iter %d: got=%+v want=%+v", name, iter, dst, src)
				}
			}
		}

		check("itsmontoya_Reflect", func(dst *DomainStruct) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", func(dst *DomainStruct) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", func(dst *DomainStruct) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", func(dst *DomainStruct) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", func(dst *DomainStruct) error {
			var rem []byte
			if rem, err = dst.UnmarshalMsg(wire); err != nil {
				return err
			}

			if len(rem) != 0 {
				t.Fatalf("unexpected trailing bytes: %d", len(rem))
			}

			return nil
		})
	})

	t.Run("SmallStruct", func(t *testing.T) {
		var (
			src  = makeSmallStructFixture()
			wire []byte
			err  error
		)

		if wire, err = encodeItsmontoya(&src); err != nil {
			t.Fatal(err)
		}

		var (
			rd     = bytes.NewReader(wire)
			decIts = messagepack.NewDecoder(rd)
			decVmi = vmihailenco.NewDecoder(rd)
			decUgo = codec.NewDecoderBytes(wire, h)
		)

		check := func(name string, decodeFn func(dst *SmallStruct) error) {
			t.Helper()
			var dst = SmallStruct{Name: "stale", Code: "OLD"}

			for iter := 0; iter < 2; iter++ {
				if err = decodeFn(&dst); err != nil {
					t.Fatalf("%s iter %d: %v", name, iter, err)
				}

				if dst != src {
					t.Fatalf("%s iter %d: got=%+v want=%+v", name, iter, dst, src)
				}
			}
		}

		check("itsmontoya_Reflect", func(dst *SmallStruct) error {
			rd.Reset(wire)
			return decIts.Decode(dst)
		})
		check("vmihailenco", func(dst *SmallStruct) error {
			rd.Reset(wire)
			return decVmi.Decode(dst)
		})
		check("shamaton", func(dst *SmallStruct) error {
			return shamaton.Unmarshal(wire, dst)
		})
		check("ugorji", func(dst *SmallStruct) error {
			decUgo.ResetBytes(wire)
			return decUgo.Decode(dst)
		})
		check("tinylib_Msgp", func(dst *SmallStruct) error {
			var rem []byte
			if rem, err = dst.UnmarshalMsg(wire); err != nil {
				return err
			}

			if len(rem) != 0 {
				t.Fatalf("unexpected trailing bytes: %d", len(rem))
			}

			return nil
		})
	})
}

func TestMsgpHelpersTrailingBytes(t *testing.T) {
	t.Run("SliceInt64", func(t *testing.T) {
		var (
			src  = []int64{1, 2, 3}
			wire = append(marshalSliceInt64Msgp(nil, src), 0x00)
			dst  []int64
		)

		if err := unmarshalSliceInt64Msgp(wire, &dst); err == nil {
			t.Fatal("expected trailing byte error")
		}
	})

	t.Run("SliceString", func(t *testing.T) {
		var (
			src  = []string{"a", "b"}
			wire = append(marshalSliceStringMsgp(nil, src), 0x00)
			dst  []string
		)

		if err := unmarshalSliceStringMsgp(wire, &dst); err == nil {
			t.Fatal("expected trailing byte error")
		}
	})

	t.Run("MapStringInt64", func(t *testing.T) {
		var (
			src  = map[string]int64{"a": 1}
			wire = append(marshalMapStringInt64Msgp(nil, src), 0x00)
			dst  = make(map[string]int64)
		)

		if err := unmarshalMapStringInt64Msgp(wire, dst); err == nil {
			t.Fatal("expected trailing byte error")
		}
	})

	t.Run("MapStringAny", func(t *testing.T) {
		var (
			src  = map[string]any{"a": int64(1)}
			wire []byte
			dst  map[string]any
			err  error
		)

		if wire, err = marshalMapStringAnyMsgp(nil, src); err != nil {
			t.Fatal(err)
		}

		wire = append(wire, 0x00)
		if err = unmarshalMapStringAnyMsgp(wire, &dst); err == nil {
			t.Fatal("expected trailing byte error")
		}
	})
}
