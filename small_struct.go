package shootout

import "github.com/tinylib/msgp/msgp"

// SmallStruct is a flat payload with representative scalar and string fields.
type SmallStruct struct {
	ID     int64
	Count  uint64
	Score  float64
	Active bool
	Name   string
	Code   string
}

// MarshalMsg implements msgp.Marshaler for SmallStruct (matching msgp generated code).
func (s *SmallStruct) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, s.Msgsize())
	o = msgp.AppendMapHeader(o, 6)
	o = msgp.AppendString(o, "ID")
	o = msgp.AppendInt64(o, s.ID)
	o = msgp.AppendString(o, "Count")
	o = msgp.AppendUint64(o, s.Count)
	o = msgp.AppendString(o, "Score")
	o = msgp.AppendFloat64(o, s.Score)
	o = msgp.AppendString(o, "Active")
	o = msgp.AppendBool(o, s.Active)
	o = msgp.AppendString(o, "Name")
	o = msgp.AppendString(o, s.Name)
	o = msgp.AppendString(o, "Code")
	o = msgp.AppendString(o, s.Code)
	return o, nil
}

// UnmarshalMsg implements msgp.Unmarshaler for SmallStruct (matching msgp generated code).
func (s *SmallStruct) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var (
		field  []byte
		zb0001 uint32
	)

	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		err = msgp.WrapError(err)
		return o, err
	}

	for zb0001 > 0 {
		zb0001--
		field, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			err = msgp.WrapError(err)
			return o, err
		}

		switch msgp.UnsafeString(field) {
		case "ID":
			s.ID, bts, err = msgp.ReadInt64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "ID")
				return o, err
			}
		case "Count":
			s.Count, bts, err = msgp.ReadUint64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Count")
				return o, err
			}
		case "Score":
			s.Score, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Score")
				return o, err
			}
		case "Active":
			s.Active, bts, err = msgp.ReadBoolBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Active")
				return o, err
			}
		case "Name":
			s.Name, bts, err = msgp.ReadStringBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Name")
				return o, err
			}
		case "Code":
			s.Code, bts, err = msgp.ReadStringBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Code")
				return o, err
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				err = msgp.WrapError(err)
				return o, err
			}
		}
	}

	o = bts
	return o, nil
}

// EncodeMsg implements msgp.Encodable for SmallStruct (matching msgp generated code).
func (s *SmallStruct) EncodeMsg(en *msgp.Writer) (err error) {
	if err = en.Append(0x86); err != nil {
		return err
	}

	if err = en.WriteString("ID"); err != nil {
		return err
	}

	if err = en.WriteInt64(s.ID); err != nil {
		return err
	}

	if err = en.WriteString("Count"); err != nil {
		return err
	}

	if err = en.WriteUint64(s.Count); err != nil {
		return err
	}

	if err = en.WriteString("Score"); err != nil {
		return err
	}

	if err = en.WriteFloat64(s.Score); err != nil {
		return err
	}

	if err = en.WriteString("Active"); err != nil {
		return err
	}

	if err = en.WriteBool(s.Active); err != nil {
		return err
	}

	if err = en.WriteString("Name"); err != nil {
		return err
	}

	if err = en.WriteString(s.Name); err != nil {
		return err
	}

	if err = en.WriteString("Code"); err != nil {
		return err
	}

	return en.WriteString(s.Code)
}

// DecodeMsg implements msgp.Decodable for SmallStruct (matching msgp generated code).
func (s *SmallStruct) DecodeMsg(dc *msgp.Reader) (err error) {
	var (
		field  []byte
		zb0001 uint32
	)

	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		err = msgp.WrapError(err)
		return err
	}

	for zb0001 > 0 {
		zb0001--
		field, err = dc.ReadMapKeyPtr()
		if err != nil {
			err = msgp.WrapError(err)
			return err
		}

		switch msgp.UnsafeString(field) {
		case "ID":
			s.ID, err = dc.ReadInt64()
			if err != nil {
				err = msgp.WrapError(err, "ID")
				return err
			}
		case "Count":
			s.Count, err = dc.ReadUint64()
			if err != nil {
				err = msgp.WrapError(err, "Count")
				return err
			}
		case "Score":
			s.Score, err = dc.ReadFloat64()
			if err != nil {
				err = msgp.WrapError(err, "Score")
				return err
			}
		case "Active":
			s.Active, err = dc.ReadBool()
			if err != nil {
				err = msgp.WrapError(err, "Active")
				return err
			}
		case "Name":
			s.Name, err = dc.ReadString()
			if err != nil {
				err = msgp.WrapError(err, "Name")
				return err
			}
		case "Code":
			s.Code, err = dc.ReadString()
			if err != nil {
				err = msgp.WrapError(err, "Code")
				return err
			}
		default:
			err = dc.Skip()
			if err != nil {
				err = msgp.WrapError(err)
				return err
			}
		}
	}

	return nil
}

// Msgsize implements msgp.Sizer for SmallStruct.
func (s *SmallStruct) Msgsize() (sz int) {
	return 1 + 3 + msgp.Int64Size + 6 + msgp.Uint64Size + 6 + msgp.Float64Size +
		7 + msgp.BoolSize + 5 + msgp.StringPrefixSize + len(s.Name) +
		5 + msgp.StringPrefixSize + len(s.Code)
}
