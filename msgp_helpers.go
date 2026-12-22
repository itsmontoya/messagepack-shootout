package shootout

import (
	"fmt"

	"github.com/tinylib/msgp/msgp"
)

func marshalSliceInt64Msgp(b []byte, src []int64) (o []byte) {
	o = msgp.AppendArrayHeader(b[:0], uint32(len(src)))
	for _, v := range src {
		o = msgp.AppendInt64(o, v)
	}

	return o
}

func unmarshalSliceInt64Msgp(bts []byte, dst *[]int64) (err error) {
	var n uint32
	if n, bts, err = msgp.ReadArrayHeaderBytes(bts); err != nil {
		return err
	}

	if cap(*dst) < int(n) {
		*dst = make([]int64, n)
	} else {
		*dst = (*dst)[:n]
	}

	for i := range *dst {
		if (*dst)[i], bts, err = msgp.ReadInt64Bytes(bts); err != nil {
			return err
		}
	}

	if len(bts) != 0 {
		return fmt.Errorf("unexpected trailing bytes: %d", len(bts))
	}

	return nil
}

func marshalSliceStringMsgp(b []byte, src []string) (o []byte) {
	o = msgp.AppendArrayHeader(b[:0], uint32(len(src)))
	for _, v := range src {
		o = msgp.AppendString(o, v)
	}

	return o
}

func unmarshalSliceStringMsgp(bts []byte, dst *[]string) (err error) {
	var n uint32
	if n, bts, err = msgp.ReadArrayHeaderBytes(bts); err != nil {
		return err
	}

	if cap(*dst) < int(n) {
		*dst = make([]string, n)
	} else {
		*dst = (*dst)[:n]
	}

	for i := range *dst {
		if (*dst)[i], bts, err = msgp.ReadStringBytes(bts); err != nil {
			return err
		}
	}

	if len(bts) != 0 {
		return fmt.Errorf("unexpected trailing bytes: %d", len(bts))
	}

	return nil
}

func marshalMapStringInt64Msgp(b []byte, src map[string]int64) (o []byte) {
	o = msgp.AppendMapHeader(b[:0], uint32(len(src)))
	for k, v := range src {
		o = msgp.AppendString(o, k)
		o = msgp.AppendInt64(o, v)
	}

	return o
}

func unmarshalMapStringInt64Msgp(bts []byte, dst map[string]int64) (err error) {
	var n uint32
	if n, bts, err = msgp.ReadMapHeaderBytes(bts); err != nil {
		return err
	}

	clear(dst)
	for i := uint32(0); i < n; i++ {
		var k string
		if k, bts, err = msgp.ReadStringBytes(bts); err != nil {
			return err
		}

		var v int64
		if v, bts, err = msgp.ReadInt64Bytes(bts); err != nil {
			return err
		}

		dst[k] = v
	}

	if len(bts) != 0 {
		return fmt.Errorf("unexpected trailing bytes: %d", len(bts))
	}

	return nil
}

func marshalMapStringAnyMsgp(b []byte, src map[string]any) (o []byte, err error) {
	return msgp.AppendMapStrIntf(b[:0], src)
}

func unmarshalMapStringAnyMsgp(bts []byte, dst *map[string]any) (err error) {
	if *dst != nil {
		clear(*dst)
	}

	var out map[string]any
	if out, bts, err = msgp.ReadMapStrIntfBytes(bts, *dst); err != nil {
		return err
	}

	if len(bts) != 0 {
		return fmt.Errorf("unexpected trailing bytes: %d", len(bts))
	}

	*dst = out
	return nil
}
