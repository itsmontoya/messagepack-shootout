# messagepack-shootout

A fair, apples-to-apples Go MessagePack benchmark shootout comparing [`github.com/itsmontoya/messagepack`](https://github.com/itsmontoya/messagepack) `v0.5.0` against the major Go MessagePack libraries.

## Environment & Library Versions

- **Hardware:** Apple M3
- **OS/Arch:** `darwin/arm64`
- **Go:** `go1.27.3`

| Library | Version | Approach | `unsafe` | External Deps | Streaming (`io.Reader`/`io.Writer`) |
| --- | --- | --- | --- | --- | --- |
| `github.com/itsmontoya/messagepack` | `v0.5.0` | Zero-`unsafe` stdlib reflection + optional typed `Encodee`/`Decodee` hooks | No | None (stdlib only) | Yes (`Encoder`/`Decoder`, `Writer`/`Reader`, no read-ahead) |
| `github.com/vmihailenco/msgpack/v5` | `v5.4.1` | Cached reflection | No | `tagparser/v2` | Yes (`Encoder`/`Decoder`) |
| `github.com/shamaton/msgpack/v2` | `v2.4.6` | Cached reflection | Yes | None (runtime) | Yes (`MarshalWrite`/`UnmarshalRead`) |
| `github.com/ugorji/go/codec` | `v1.3.2` | Cached reflection (`MsgpackHandle`) | Optional/limited | None (runtime) | Yes (`Encoder`/`Decoder`) |
| `github.com/tinylib/msgp` | `v1.6.5` | Code-gen style typed methods (written inline in this harness) | Yes (`UnsafeString`, zero-copy keys) | `philhofer/fwd` | Yes (`msgp.Writer`/`msgp.Reader`) |

> **Note:** `itsmontoya_Typed` uses hand-written `EncodeMessagePack`/`DecodeMessagePack` hooks on wrapper types (`SmallStructTyped`, `DomainStructTyped`), while `tinylib_Msgp` uses matching `msgp`-style generated methods directly on `SmallStruct`/`DomainStruct` plus helper functions for slices and maps. None of the structs use tags because all five libraries match exported Go field names by default.

## Benchmark Methodology

- **Reuse & timer discipline:** Every benchmark reuses buffers, encoders, decoders, and decode destinations outside the timed loop, calls `b.ResetTimer()` immediately before `for i := 0; i < b.N; i++`, reports allocations via `b.ReportAllocs()`, sets throughput via `b.SetBytes(int64(len(wire)))`, and assigns results to package-level sinks.
- **Slice-header boxing on `Encode(slice)`:** Benchmarks pass `[]int64` and `[]string` by value (`enc.Encode(src)`) to match standard Go `Encode(any)` usage. Boxing a 24-byte slice header into an `any` interface value costs `24 B / 1 alloc` (vs. `0 allocs` if passed as `&src`). Structs (`&src`), maps (reference types), and typed `tinylib_Msgp` helpers do not incur this interface-header allocation.
- **Streaming setup:** `opaqueWriter` and `opaqueReader` wrap `io.Discard` / `*bytes.Buffer` and `*bytes.Reader` so codecs exercise true `io.Writer` / `io.Reader` streaming paths rather than type-asserting concrete in-memory buffer types.
- **Correctness guarantees:** `go test -count=1 -race ./...` validates cross-codec wire compatibility, round-trip value equivalence, trailing-byte rejection on `msgp` collection helpers, `opaqueWriter` byte counting, and 2-iteration destination-reuse semantics across all benchmarked libraries and payloads.

## Results

All numbers below are **medians across 5 runs** (`-count=5`). Lower is better for `ns/op`, `B/op`, and `allocs/op`; higher is better for `MB/s`.

### Highlights (`v0.5.0`)

- **Leads all slice & map workloads + streaming encode:** Pure-stdlib, zero-`unsafe` `itsmontoya/messagepack` `v0.5.0` posts the fastest 5-run median across all 8 slice and map encode/decode benchmarks (`[]int64`, `[]string`, `map[string]int64`, `map[string]any`) and leads `StreamDomainStruct` Encode (`itsmontoya_Typed` at `93.09 ns/op`, `itsmontoya_Reflect` at `102.40 ns/op` vs. `tinylib_Msgp` at `108.30 ns/op`).
- **1-alloc string-slab decoding:** Batched string-slab allocation reduces `[]string` Decode to `1408 B/op` / `1 alloc/op` (`455.40 ns/op`) and `map[string]int64` Decode to `288 B/op` / `1 alloc/op` (`582.10 ns/op`), versus `64` and `32` allocs/op respectively for `vmihailenco`, `ugorji`, and `tinylib_Msgp`.
- **Fewer struct & mixed-map decode allocations:** `DomainStruct` Decode (`itsmontoya_Reflect`) runs in `192.50 ns/op` with `80 B/op` / `3 allocs/op` (outperforming `itsmontoya_Typed` at `203.90 ns/op` / `7 allocs/op`), and `map[string]any` Decode runs in `425.20 ns/op` with `232 B/op` / `10 allocs/op`.

### Structs

#### `SmallStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 51.16 | 1739.63 | 0 | 0 |
| `itsmontoya_Typed` | 45.98 | 1935.72 | 0 | 0 |
| `vmihailenco` | 134.20 | 663.26 | 0 | 0 |
| `shamaton` | 141.40 | 629.51 | 144 | 2 |
| `ugorji` | 92.19 | 965.42 | 0 | 0 |
| `tinylib_Msgp` | 31.36 | 2838.20 | 0 | 0 |

#### `SmallStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 99.44 | 895.03 | 40 | 2 |
| `itsmontoya_Typed` | 93.66 | 950.22 | 40 | 2 |
| `vmihailenco` | 263.20 | 338.10 | 40 | 2 |
| `shamaton` | 127.10 | 700.01 | 72 | 3 |
| `ugorji` | 173.20 | 513.78 | 40 | 2 |
| `tinylib_Msgp` | 46.81 | 1901.27 | 40 | 2 |

#### `DomainStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 98.05 | 1743.97 | 0 | 0 |
| `itsmontoya_Typed` | 91.09 | 1877.21 | 0 | 0 |
| `vmihailenco` | 280.60 | 609.46 | 24 | 1 |
| `shamaton` | 294.10 | 581.46 | 272 | 4 |
| `ugorji` | 168.90 | 1012.46 | 0 | 0 |
| `tinylib_Msgp` | 66.65 | 2565.45 | 0 | 0 |

#### `DomainStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 192.50 | 888.15 | 80 | 3 |
| `itsmontoya_Typed` | 203.90 | 838.47 | 80 | 7 |
| `vmihailenco` | 514.50 | 332.38 | 80 | 7 |
| `shamaton` | 296.80 | 576.07 | 216 | 10 |
| `ugorji` | 354.30 | 482.62 | 80 | 7 |
| `tinylib_Msgp` | 117.70 | 1452.63 | 80 | 7 |

### Streaming

#### `StreamDomainStruct` Encode (opaque `io.Writer`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 102.40 | 1669.19 | 0 | 0 |
| `itsmontoya_Typed` | 93.09 | 1837.00 | 0 | 0 |
| `vmihailenco` | 815.10 | 209.79 | 46 | 23 |
| `shamaton_v2` | 282.50 | 605.40 | 72 | 2 |
| `ugorji` | 254.90 | 670.92 | 0 | 0 |
| `tinylib_Msgp` | 108.30 | 1578.42 | 0 | 0 |

#### `StreamDomainStruct` Decode (opaque `io.Reader`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 371.30 | 460.59 | 80 | 7 |
| `itsmontoya_Typed` | 319.90 | 534.49 | 80 | 7 |
| `vmihailenco` | 546.60 | 312.85 | 80 | 7 |
| `shamaton_v2` | 687.30 | 248.82 | 328 | 26 |
| `ugorji` | 628.10 | 272.26 | 636 | 7 |
| `tinylib_Msgp` | 212.90 | 803.16 | 80 | 7 |

### Slices

#### `[]int64` (128 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 197.70 | 2918.52 | 24 | 1 |
| `vmihailenco` | 1944.00 | 296.78 | 24 | 1 |
| `shamaton` | 637.20 | 905.51 | 712 | 3 |
| `ugorji` | 611.50 | 943.59 | 24 | 1 |
| `tinylib_Msgp` | 276.10 | 2089.75 | 0 | 0 |

#### `[]int64` (128 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 231.30 | 2494.24 | 0 | 0 |
| `vmihailenco` | 3249.00 | 177.59 | 24 | 1 |
| `shamaton` | 549.60 | 1049.82 | 1080 | 3 |
| `ugorji` | 487.40 | 1183.84 | 0 | 0 |
| `tinylib_Msgp` | 257.30 | 2242.93 | 0 | 0 |

#### `[]string` (64 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 153.10 | 9631.75 | 24 | 1 |
| `vmihailenco` | 380.60 | 3875.00 | 24 | 1 |
| `shamaton` | 318.00 | 4638.87 | 1608 | 3 |
| `ugorji` | 374.90 | 3934.22 | 24 | 1 |
| `tinylib_Msgp` | 174.20 | 8466.76 | 0 | 0 |

#### `[]string` (64 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 455.40 | 3238.82 | 1408 | 1 |
| `vmihailenco` | 1118.00 | 1319.17 | 1536 | 64 |
| `shamaton` | 809.60 | 1821.93 | 2744 | 67 |
| `ugorji` | 927.40 | 1590.50 | 1536 | 64 |
| `tinylib_Msgp` | 576.50 | 2558.53 | 1536 | 64 |

### Maps

#### `map[string]int64` (32 entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 330.90 | 1447.35 | 0 | 0 |
| `vmihailenco` | 1926.00 | 248.68 | 768 | 64 |
| `shamaton` | 662.00 | 723.54 | 528 | 2 |
| `ugorji` | 644.50 | 743.20 | 96 | 1 |
| `tinylib_Msgp` | 360.40 | 1329.04 | 0 | 0 |

#### `map[string]int64` (32 entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 582.10 | 822.90 | 288 | 1 |
| `vmihailenco` | 3262.00 | 146.83 | 1280 | 96 |
| `shamaton` | 927.70 | 516.32 | 2424 | 37 |
| `ugorji` | 1378.00 | 347.59 | 512 | 32 |
| `tinylib_Msgp` | 712.40 | 672.36 | 512 | 32 |

#### `map[string]any` (16 mixed entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 198.50 | 931.83 | 0 | 0 |
| `vmihailenco` | 354.50 | 521.88 | 0 | 0 |
| `shamaton` | 1372.00 | 134.81 | 2192 | 40 |
| `ugorji` | 278.40 | 664.60 | 0 | 0 |
| `tinylib_Msgp` | 213.10 | 868.13 | 0 | 0 |

#### `map[string]any` (16 mixed entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 425.20 | 435.07 | 232 | 10 |
| `vmihailenco` | 820.10 | 225.58 | 1480 | 33 |
| `shamaton` | 1545.00 | 119.74 | 784 | 62 |
| `ugorji` | 1663.00 | 111.22 | 328 | 36 |
| `tinylib_Msgp` | 503.80 | 367.22 | 272 | 29 |

## Reproduction

```bash
go test -count=1 -race ./...
go test -run=^$ -bench=. -benchmem -count=5 ./...
```

### Testing Against a Local Checkout

To benchmark against a sibling `../messagepack` checkout, temporarily add and then remove a `replace` directive:

```bash
go mod edit -replace=github.com/itsmontoya/messagepack=../messagepack
go mod edit -dropreplace=github.com/itsmontoya/messagepack
```
