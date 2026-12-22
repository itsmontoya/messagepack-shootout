package shootout

import (
	"bytes"
	"io"
	"testing"

	"github.com/itsmontoya/messagepack"
	shamaton "github.com/shamaton/msgpack/v2"
	"github.com/tinylib/msgp/msgp"
	"github.com/ugorji/go/codec"
	vmihailenco "github.com/vmihailenco/msgpack/v5"
)

var (
	sinkBytes          []byte
	sinkInt            int
	sinkSmall          SmallStruct
	sinkSmallTyped     SmallStructTyped
	sinkDomain         DomainStruct
	sinkDomainTyped    DomainStructTyped
	sinkSliceInt64     []int64
	sinkSliceString    []string
	sinkMapStringInt64 map[string]int64
	sinkMapStringAny   map[string]any
	sinkErr            error
)

func mustEncodeWire(b *testing.B, v any) (wire []byte) {
	b.Helper()
	var err error
	if wire, err = encodeItsmontoya(v); err != nil {
		b.Fatal(err)
	}

	return wire
}

func BenchmarkEncodeSmallStruct(b *testing.B) {
	var (
		src   = makeSmallStructFixture()
		typed = SmallStructTyped(src)
		wire  = mustEncodeWire(b, &src)
		h     = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(256)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(256)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&typed)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(256)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, 256)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, 256)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = src.MarshalMsg(out[:0])
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeSmallStruct(b *testing.B) {
	var (
		src  = makeSmallStructFixture()
		wire = mustEncodeWire(b, &src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst SmallStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmall = dst
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst SmallStructTyped
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmallTyped = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst SmallStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmall = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst SmallStruct
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmall = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst SmallStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmall = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst SmallStruct
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, sinkErr = dst.UnmarshalMsg(wire)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSmall = dst
	})
}

func BenchmarkEncodeDomainStruct(b *testing.B) {
	var (
		src   = makeDomainStructFixture()
		typed = DomainStructTyped(src)
		wire  = mustEncodeWire(b, &src)
		h     = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(512)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(512)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&typed)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(512)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, 512)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, 512)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = src.MarshalMsg(out[:0])
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeDomainStruct(b *testing.B) {
	var (
		src  = makeDomainStructFixture()
		wire = mustEncodeWire(b, &src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst DomainStructTyped
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomainTyped = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst DomainStruct
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst DomainStruct
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, sinkErr = dst.UnmarshalMsg(wire)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})
}

func BenchmarkEncodeSliceInt64(b *testing.B) {
	// Passing src by value matches standard Go Encode(slice) APIs and ../messagepack/README.md.
	// Note: boxing a slice header into any costs 24 B / 1 alloc compared to passing &src.
	var (
		src  = makeSliceInt64Fixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, len(wire)+64)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, len(wire)+64)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = marshalSliceInt64Msgp(out, src)
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeSliceInt64(b *testing.B) {
	var (
		src  = makeSliceInt64Fixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst = make([]int64, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceInt64 = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst = make([]int64, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceInt64 = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst = make([]int64, 0, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceInt64 = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst = make([]int64, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceInt64 = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst = make([]int64, 0, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = unmarshalSliceInt64Msgp(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceInt64 = dst
	})
}

func BenchmarkEncodeSliceString(b *testing.B) {
	// Passing src by value matches standard Go Encode(slice) APIs and ../messagepack/README.md.
	// Note: boxing a slice header into any costs 24 B / 1 alloc compared to passing &src.
	var (
		src  = makeSliceStringFixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, len(wire)+64)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, len(wire)+64)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = marshalSliceStringMsgp(out, src)
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeSliceString(b *testing.B) {
	var (
		src  = makeSliceStringFixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst = make([]string, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceString = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst = make([]string, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceString = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst = make([]string, 0, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceString = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst = make([]string, 0, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceString = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst = make([]string, 0, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = unmarshalSliceStringMsgp(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkSliceString = dst
	})
}

func BenchmarkEncodeMapStringInt64(b *testing.B) {
	var (
		src  = makeMapStringInt64Fixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, len(wire)+64)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, len(wire)+64)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = marshalMapStringInt64Msgp(out, src)
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeMapStringInt64(b *testing.B) {
	var (
		src  = makeMapStringInt64Fixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst = make(map[string]int64, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringInt64 = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst = make(map[string]int64, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringInt64 = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst = make(map[string]int64, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringInt64 = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst = make(map[string]int64, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringInt64 = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst = make(map[string]int64, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = unmarshalMapStringInt64Msgp(wire, dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringInt64 = dst
	})
}

func BenchmarkEncodeMapStringAny(b *testing.B) {
	var (
		src  = makeMapStringAnyFixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = messagepack.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var buf bytes.Buffer
		buf.Grow(len(wire) + 64)
		var enc = vmihailenco.NewEncoder(&buf)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = buf.Bytes()
	})

	b.Run("shamaton", func(b *testing.B) {
		var out []byte
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = shamaton.Marshal(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			out = make([]byte, 0, len(wire)+64)
			enc = codec.NewEncoderBytes(&out, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out = out[:0]
			enc.ResetBytes(&out)
			sinkErr = enc.Encode(src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var out = make([]byte, 0, len(wire)+64)
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			out, sinkErr = marshalMapStringAnyMsgp(out, src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkBytes = out
	})
}

func BenchmarkDecodeMapStringAny(b *testing.B) {
	var (
		src  = makeMapStringAnyFixture()
		wire = mustEncodeWire(b, src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = messagepack.NewDecoder(rd)
			dst = make(map[string]any, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringAny = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd  = bytes.NewReader(wire)
			dec = vmihailenco.NewDecoder(rd)
			dst = make(map[string]any, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringAny = dst
	})

	b.Run("shamaton", func(b *testing.B) {
		var dst = make(map[string]any, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.Unmarshal(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringAny = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dec = codec.NewDecoderBytes(wire, h)
			dst = make(map[string]any, len(src))
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			dec.ResetBytes(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringAny = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var dst = make(map[string]any, len(src))
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = unmarshalMapStringAnyMsgp(wire, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkMapStringAny = dst
	})
}

func BenchmarkStreamDomainStructEncode(b *testing.B) {
	var (
		src   = makeDomainStructFixture()
		typed = DomainStructTyped(src)
		wire  = mustEncodeWire(b, &src)
		h     = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var (
			dst = opaqueWriter{w: io.Discard}
			enc = messagepack.NewEncoder(&dst)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var (
			dst = opaqueWriter{w: io.Discard}
			enc = messagepack.NewEncoder(&dst)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = enc.Encode(&typed)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			dst = opaqueWriter{w: io.Discard}
			enc = vmihailenco.NewEncoder(&dst)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})

	b.Run("shamaton_v2", func(b *testing.B) {
		var dst = opaqueWriter{w: io.Discard}
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = shamaton.MarshalWrite(&dst, &src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			dst = opaqueWriter{w: io.Discard}
			enc = codec.NewEncoder(&dst, h)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = enc.Encode(&src)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var (
			dst = opaqueWriter{w: io.Discard}
			mw  = msgp.NewWriter(&dst)
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkErr = src.EncodeMsg(mw)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}

			sinkErr = mw.Flush()
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkInt = int(dst.n)
	})
}

func BenchmarkStreamDomainStructDecode(b *testing.B) {
	var (
		src  = makeDomainStructFixture()
		wire = mustEncodeWire(b, &src)
		h    = newUgorjiHandle()
	)

	b.Run("itsmontoya_Reflect", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			dec           = messagepack.NewDecoder(or)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("itsmontoya_Typed", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			dec           = messagepack.NewDecoder(or)
			dst DomainStructTyped
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomainTyped = dst
	})

	b.Run("vmihailenco", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			dec           = vmihailenco.NewDecoder(or)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("shamaton_v2", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = shamaton.UnmarshalRead(or, &dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("ugorji", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			dec           = codec.NewDecoder(or, h)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			sinkErr = dec.Decode(&dst)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})

	b.Run("tinylib_Msgp", func(b *testing.B) {
		var (
			rd            = bytes.NewReader(wire)
			or  io.Reader = opaqueReader{r: rd}
			mr            = msgp.NewReader(or)
			dst DomainStruct
		)

		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rd.Reset(wire)
			mr.Reset(or)
			sinkErr = dst.DecodeMsg(mr)
			if sinkErr != nil {
				b.Fatal(sinkErr)
			}
		}

		sinkDomain = dst
	})
}
