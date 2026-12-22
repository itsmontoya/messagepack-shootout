package shootout

import "github.com/itsmontoya/messagepack"

// DomainStructTyped wraps DomainStruct to implement itsmontoya/messagepack Encodee/Decodee hooks.
type DomainStructTyped DomainStruct

// EncodeMessagePack writes DomainStructTyped as a MessagePack map using exact Go field names.
func (d *DomainStructTyped) EncodeMessagePack(w messagepack.Writer) (err error) {
	if err = w.EncodeMapHeader(7); err != nil {
		return err
	}

	if err = w.EncodeString("ID"); err != nil {
		return err
	}

	if err = w.EncodeUint64(d.ID); err != nil {
		return err
	}

	if err = w.EncodeString("UserID"); err != nil {
		return err
	}

	if err = w.EncodeInt64(d.UserID); err != nil {
		return err
	}

	if err = w.EncodeString("Amount"); err != nil {
		return err
	}

	if err = w.EncodeFloat64(d.Amount); err != nil {
		return err
	}

	if err = w.EncodeString("Verified"); err != nil {
		return err
	}

	if err = w.EncodeBool(d.Verified); err != nil {
		return err
	}

	if err = w.EncodeString("Region"); err != nil {
		return err
	}

	if err = w.EncodeString(d.Region); err != nil {
		return err
	}

	if err = w.EncodeString("Tags"); err != nil {
		return err
	}

	if err = w.EncodeArrayHeader(uint32(len(d.Tags))); err != nil {
		return err
	}

	for _, tag := range d.Tags {
		if err = w.EncodeString(tag); err != nil {
			return err
		}
	}

	if err = w.EncodeString("Meta"); err != nil {
		return err
	}

	if err = w.EncodeMapHeader(3); err != nil {
		return err
	}

	if err = w.EncodeString("Source"); err != nil {
		return err
	}

	if err = w.EncodeString(d.Meta.Source); err != nil {
		return err
	}

	if err = w.EncodeString("Version"); err != nil {
		return err
	}

	if err = w.EncodeInt64(int64(d.Meta.Version)); err != nil {
		return err
	}

	if err = w.EncodeString("Retry"); err != nil {
		return err
	}

	return w.EncodeBool(d.Meta.Retry)
}

// DecodeMessagePack reads DomainStructTyped from a MessagePack map using exact Go field names.
func (d *DomainStructTyped) DecodeMessagePack(r messagepack.Reader) (err error) {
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
			d.ID, err = r.DecodeUint64()
		case "UserID":
			d.UserID, err = r.DecodeInt64()
		case "Amount":
			d.Amount, err = r.DecodeFloat64()
		case "Verified":
			d.Verified, err = r.DecodeBool()
		case "Region":
			d.Region, err = r.DecodeString()
		case "Tags":
			var n uint32
			if n, err = r.DecodeArrayHeader(); err != nil {
				return err
			}

			if cap(d.Tags) < int(n) {
				d.Tags = make([]string, n)
			} else {
				d.Tags = d.Tags[:n]
			}

			for j := uint32(0); j < n; j++ {
				if d.Tags[j], err = r.DecodeString(); err != nil {
					return err
				}
			}
		case "Meta":
			var mc uint32
			if mc, err = r.DecodeMapHeader(); err != nil {
				return err
			}

			for j := uint32(0); j < mc; j++ {
				var mkey string
				if mkey, err = r.DecodeString(); err != nil {
					return err
				}

				switch mkey {
				case "Source":
					d.Meta.Source, err = r.DecodeString()
				case "Version":
					var v int64
					v, err = r.DecodeInt64()
					d.Meta.Version = int32(v)
				case "Retry":
					d.Meta.Retry, err = r.DecodeBool()
				default:
					err = r.Skip()
				}

				if err != nil {
					return err
				}
			}
		default:
			err = r.Skip()
		}

		if err != nil {
			return err
		}
	}

	return nil
}
