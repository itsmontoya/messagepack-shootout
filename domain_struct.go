package shootout

import "github.com/tinylib/msgp/msgp"

// DomainStruct is a nested event/order-style payload.
type DomainStruct struct {
	ID       uint64
	UserID   int64
	Amount   float64
	Verified bool
	Region   string
	Tags     []string
	Meta     MetaStruct
}

// MarshalMsg implements msgp.Marshaler for DomainStruct (matching msgp generated code).
func (d *DomainStruct) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, d.Msgsize())
	o = msgp.AppendMapHeader(o, 7)
	o = msgp.AppendString(o, "ID")
	o = msgp.AppendUint64(o, d.ID)
	o = msgp.AppendString(o, "UserID")
	o = msgp.AppendInt64(o, d.UserID)
	o = msgp.AppendString(o, "Amount")
	o = msgp.AppendFloat64(o, d.Amount)
	o = msgp.AppendString(o, "Verified")
	o = msgp.AppendBool(o, d.Verified)
	o = msgp.AppendString(o, "Region")
	o = msgp.AppendString(o, d.Region)
	o = msgp.AppendString(o, "Tags")
	o = msgp.AppendArrayHeader(o, uint32(len(d.Tags)))
	for _, tag := range d.Tags {
		o = msgp.AppendString(o, tag)
	}

	o = msgp.AppendString(o, "Meta")
	return d.Meta.MarshalMsg(o)
}

// UnmarshalMsg implements msgp.Unmarshaler for DomainStruct (matching msgp generated code).
func (d *DomainStruct) UnmarshalMsg(bts []byte) (o []byte, err error) {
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
			d.ID, bts, err = msgp.ReadUint64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "ID")
				return o, err
			}
		case "UserID":
			d.UserID, bts, err = msgp.ReadInt64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "UserID")
				return o, err
			}
		case "Amount":
			d.Amount, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Amount")
				return o, err
			}
		case "Verified":
			d.Verified, bts, err = msgp.ReadBoolBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Verified")
				return o, err
			}
		case "Region":
			d.Region, bts, err = msgp.ReadStringBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Region")
				return o, err
			}
		case "Tags":
			var zb0002 uint32
			zb0002, bts, err = msgp.ReadArrayHeaderBytes(bts)
			if err != nil {
				err = msgp.WrapError(err, "Tags")
				return o, err
			}

			if cap(d.Tags) >= int(zb0002) {
				d.Tags = d.Tags[:zb0002]
			} else {
				d.Tags = make([]string, zb0002)
			}

			for i := range d.Tags {
				d.Tags[i], bts, err = msgp.ReadStringBytes(bts)
				if err != nil {
					err = msgp.WrapError(err, "Tags", i)
					return o, err
				}
			}
		case "Meta":
			bts, err = d.Meta.UnmarshalMsg(bts)
			if err != nil {
				err = msgp.WrapError(err, "Meta")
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

// EncodeMsg implements msgp.Encodable for DomainStruct (matching msgp generated code).
func (d *DomainStruct) EncodeMsg(en *msgp.Writer) (err error) {
	if err = en.Append(0x87); err != nil {
		return err
	}

	if err = en.WriteString("ID"); err != nil {
		return err
	}

	if err = en.WriteUint64(d.ID); err != nil {
		return err
	}

	if err = en.WriteString("UserID"); err != nil {
		return err
	}

	if err = en.WriteInt64(d.UserID); err != nil {
		return err
	}

	if err = en.WriteString("Amount"); err != nil {
		return err
	}

	if err = en.WriteFloat64(d.Amount); err != nil {
		return err
	}

	if err = en.WriteString("Verified"); err != nil {
		return err
	}

	if err = en.WriteBool(d.Verified); err != nil {
		return err
	}

	if err = en.WriteString("Region"); err != nil {
		return err
	}

	if err = en.WriteString(d.Region); err != nil {
		return err
	}

	if err = en.WriteString("Tags"); err != nil {
		return err
	}

	if err = en.WriteArrayHeader(uint32(len(d.Tags))); err != nil {
		return err
	}

	for _, tag := range d.Tags {
		if err = en.WriteString(tag); err != nil {
			return err
		}
	}

	if err = en.WriteString("Meta"); err != nil {
		return err
	}

	return d.Meta.EncodeMsg(en)
}

// DecodeMsg implements msgp.Decodable for DomainStruct (matching msgp generated code).
func (d *DomainStruct) DecodeMsg(dc *msgp.Reader) (err error) {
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
			d.ID, err = dc.ReadUint64()
			if err != nil {
				err = msgp.WrapError(err, "ID")
				return err
			}
		case "UserID":
			d.UserID, err = dc.ReadInt64()
			if err != nil {
				err = msgp.WrapError(err, "UserID")
				return err
			}
		case "Amount":
			d.Amount, err = dc.ReadFloat64()
			if err != nil {
				err = msgp.WrapError(err, "Amount")
				return err
			}
		case "Verified":
			d.Verified, err = dc.ReadBool()
			if err != nil {
				err = msgp.WrapError(err, "Verified")
				return err
			}
		case "Region":
			d.Region, err = dc.ReadString()
			if err != nil {
				err = msgp.WrapError(err, "Region")
				return err
			}
		case "Tags":
			var zb0002 uint32
			zb0002, err = dc.ReadArrayHeader()
			if err != nil {
				err = msgp.WrapError(err, "Tags")
				return err
			}

			if cap(d.Tags) >= int(zb0002) {
				d.Tags = d.Tags[:zb0002]
			} else {
				d.Tags = make([]string, zb0002)
			}

			for i := range d.Tags {
				d.Tags[i], err = dc.ReadString()
				if err != nil {
					err = msgp.WrapError(err, "Tags", i)
					return err
				}
			}
		case "Meta":
			err = d.Meta.DecodeMsg(dc)
			if err != nil {
				err = msgp.WrapError(err, "Meta")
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

// Msgsize implements msgp.Sizer for DomainStruct.
func (d *DomainStruct) Msgsize() (sz int) {
	sz = 1 + 3 + msgp.Uint64Size + 7 + msgp.Int64Size + 7 + msgp.Float64Size +
		9 + msgp.BoolSize + 7 + msgp.StringPrefixSize + len(d.Region) +
		5 + msgp.ArrayHeaderSize
	for _, tag := range d.Tags {
		sz += msgp.StringPrefixSize + len(tag)
	}

	sz += 5 + d.Meta.Msgsize()
	return sz
}
