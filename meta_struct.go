package shootout

import "github.com/tinylib/msgp/msgp"

// MetaStruct holds nested metadata for DomainStruct.
type MetaStruct struct {
	Source  string
	Version int32
	Retry   bool
}

// MarshalMsg implements msgp.Marshaler for MetaStruct.
func (m *MetaStruct) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, m.Msgsize())
	o = msgp.AppendMapHeader(o, 3)
	o = msgp.AppendString(o, "Source")
	o = msgp.AppendString(o, m.Source)
	o = msgp.AppendString(o, "Version")
	o = msgp.AppendInt32(o, m.Version)
	o = msgp.AppendString(o, "Retry")
	o = msgp.AppendBool(o, m.Retry)
	return o, nil
}

// UnmarshalMsg implements msgp.Unmarshaler for MetaStruct.
func (m *MetaStruct) UnmarshalMsg(bts []byte) (o []byte, err error) {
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
		case "Source":
			m.Source, bts, err = msgp.ReadStringBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Source")
				return o, err
			}
		case "Version":
			m.Version, bts, err = msgp.ReadInt32Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Version")
				return o, err
			}
		case "Retry":
			m.Retry, bts, err = msgp.ReadBoolBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Retry")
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

// EncodeMsg implements msgp.Encodable for MetaStruct.
func (m *MetaStruct) EncodeMsg(en *msgp.Writer) (err error) {
	if err = en.Append(0x83); err != nil {
		return err
	}

	if err = en.WriteString("Source"); err != nil {
		return err
	}

	if err = en.WriteString(m.Source); err != nil {
		return err
	}

	if err = en.WriteString("Version"); err != nil {
		return err
	}

	if err = en.WriteInt32(m.Version); err != nil {
		return err
	}

	if err = en.WriteString("Retry"); err != nil {
		return err
	}

	return en.WriteBool(m.Retry)
}

// DecodeMsg implements msgp.Decodable for MetaStruct.
func (m *MetaStruct) DecodeMsg(dc *msgp.Reader) (err error) {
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
		case "Source":
			m.Source, err = dc.ReadString()
			if err != nil {
				err = msgp.WrapError(err, "Source")
				return err
			}
		case "Version":
			m.Version, err = dc.ReadInt32()
			if err != nil {
				err = msgp.WrapError(err, "Version")
				return err
			}
		case "Retry":
			m.Retry, err = dc.ReadBool()
			if err != nil {
				err = msgp.WrapError(err, "Retry")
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

// Msgsize implements msgp.Sizer for MetaStruct.
func (m *MetaStruct) Msgsize() (sz int) {
	return 1 + 7 + msgp.StringPrefixSize + len(m.Source) + 8 + msgp.Int32Size + 6 + msgp.BoolSize
}
