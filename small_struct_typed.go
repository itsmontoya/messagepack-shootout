package shootout

import "github.com/itsmontoya/messagepack"

// SmallStructTyped wraps SmallStruct to implement itsmontoya/messagepack Encodee/Decodee hooks.
type SmallStructTyped SmallStruct

// EncodeMessagePack writes SmallStructTyped as a MessagePack map using exact Go field names.
func (s *SmallStructTyped) EncodeMessagePack(w messagepack.Writer) (err error) {
	if err = w.EncodeMapHeader(6); err != nil {
		return err
	}

	if err = w.EncodeString("ID"); err != nil {
		return err
	}

	if err = w.EncodeInt64(s.ID); err != nil {
		return err
	}

	if err = w.EncodeString("Count"); err != nil {
		return err
	}

	if err = w.EncodeUint64(s.Count); err != nil {
		return err
	}

	if err = w.EncodeString("Score"); err != nil {
		return err
	}

	if err = w.EncodeFloat64(s.Score); err != nil {
		return err
	}

	if err = w.EncodeString("Active"); err != nil {
		return err
	}

	if err = w.EncodeBool(s.Active); err != nil {
		return err
	}

	if err = w.EncodeString("Name"); err != nil {
		return err
	}

	if err = w.EncodeString(s.Name); err != nil {
		return err
	}

	if err = w.EncodeString("Code"); err != nil {
		return err
	}

	return w.EncodeString(s.Code)
}

// DecodeMessagePack reads SmallStructTyped from a MessagePack map using exact Go field names.
func (s *SmallStructTyped) DecodeMessagePack(r messagepack.Reader) (err error) {
	var count uint32
	if count, err = r.DecodeMapHeader(); err != nil {
		return err
	}

	for i := uint32(0); i < count; i++ {
		var key string
		if key, err = r.DecodeString(); err != nil {
			return err
		}

		switch key {
		case "ID":
			s.ID, err = r.DecodeInt64()
		case "Count":
			s.Count, err = r.DecodeUint64()
		case "Score":
			s.Score, err = r.DecodeFloat64()
		case "Active":
			s.Active, err = r.DecodeBool()
		case "Name":
			s.Name, err = r.DecodeString()
		case "Code":
			s.Code, err = r.DecodeString()
		default:
			err = r.Skip()
		}

		if err != nil {
			return err
		}
	}

	return nil
}
