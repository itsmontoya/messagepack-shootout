# messagepack-shootout

A fair, apples-to-apples Go MessagePack benchmark shootout comparing [`github.com/itsmontoya/messagepack`](https://github.com/itsmontoya/messagepack) `v0.7.1` against the major Go MessagePack libraries.

## Environment & Library Versions

- **Hardware:** Apple M3
- **OS/Arch:** `darwin/arm64`
- **Go:** `go1.27.3`

| Library | Version | Approach | `unsafe` | External Deps | Streaming (`io.Reader`/`io.Writer`) |
| --- | --- | --- | --- | --- | --- |
| `github.com/itsmontoya/messagepack` | `v0.7.1` | Zero-`unsafe` stdlib reflection + optional typed `Encodee`/`Decodee` hooks | No | None (stdlib only) | Yes (`Encoder`/`Decoder`, `Writer`/`Reader`, no read-ahead) |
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

### Highlights (`v0.7.1`)

- **Leads all slice & map workloads + streaming encode:** Pure-stdlib, zero-`unsafe` `itsmontoya/messagepack` `v0.7.1` posts the fastest 5-run median across all 8 slice and map encode/decode benchmarks (`[]int64`, `[]string`, `map[string]int64`, `map[string]any`) and leads `StreamDomainStruct` Encode (`itsmontoya_Typed` at `92.30 ns/op`, `itsmontoya_Reflect` at `102.60 ns/op` vs. `tinylib_Msgp` at `108.10 ns/op`).
- **`itsmontoya_Reflect` outperforms `itsmontoya_Typed` on all three struct decode workloads:** `SmallStruct` Decode runs in `85.28 ns/op` (`40 B/op` / `2 allocs/op` vs. `94.22 ns/op` for `itsmontoya_Typed`), `DomainStruct` Decode runs in `191.60 ns/op` (`80 B/op` / `3 allocs/op` vs. `206.80 ns/op` / `7 allocs/op`), and `StreamDomainStruct` Decode drops from `7` to `3 allocs/op` at `284.80 ns/op` (`80 B/op` / `3 allocs/op` vs. `323.50 ns/op` / `7 allocs/op`).
- **1-alloc string-slab decoding:** Batched string-slab allocation keeps `[]string` Decode at `1408 B/op` / `1 alloc/op` (`456.80 ns/op`) and `map[string]int64` Decode at `288 B/op` / `1 alloc/op` (`584.30 ns/op`), versus `64` and `32` allocs/op respectively for `vmihailenco`, `ugorji`, and `tinylib_Msgp`, while `map[string]any` Decode runs in `427.40 ns/op` with `232 B/op` / `10 allocs/op`.

### Structs

#### `SmallStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 52.03 | 1710.60 | 0 | 0 |
| `itsmontoya_Typed` | 46.60 | 1909.77 | 0 | 0 |
| `vmihailenco` | 138.00 | 645.06 | 0 | 0 |
| `shamaton` | 141.60 | 628.33 | 144 | 2 |
| `ugorji` | 91.74 | 970.12 | 0 | 0 |
| `tinylib_Msgp` | 31.45 | 2830.01 | 0 | 0 |

#### `SmallStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 85.28 | 1043.61 | 40 | 2 |
| `itsmontoya_Typed` | 94.22 | 944.56 | 40 | 2 |
| `vmihailenco` | 262.80 | 338.71 | 40 | 2 |
| `shamaton` | 128.80 | 690.97 | 72 | 3 |
| `ugorji` | 177.40 | 501.60 | 40 | 2 |
| `tinylib_Msgp` | 45.81 | 1942.68 | 40 | 2 |

#### `DomainStruct` Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 98.85 | 1729.84 | 0 | 0 |
| `itsmontoya_Typed` | 91.05 | 1878.13 | 0 | 0 |
| `vmihailenco` | 293.90 | 581.89 | 24 | 1 |
| `shamaton` | 290.10 | 589.55 | 272 | 4 |
| `ugorji` | 169.30 | 1010.24 | 0 | 0 |
| `tinylib_Msgp` | 66.12 | 2586.03 | 0 | 0 |

#### `DomainStruct` Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 191.60 | 892.26 | 80 | 3 |
| `itsmontoya_Typed` | 206.80 | 826.71 | 80 | 7 |
| `vmihailenco` | 517.70 | 330.32 | 80 | 7 |
| `shamaton` | 295.00 | 579.60 | 216 | 10 |
| `ugorji` | 359.60 | 475.59 | 80 | 7 |
| `tinylib_Msgp` | 118.80 | 1438.83 | 80 | 7 |

### Streaming

#### `StreamDomainStruct` Encode (opaque `io.Writer`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 102.60 | 1667.10 | 0 | 0 |
| `itsmontoya_Typed` | 92.30 | 1852.63 | 0 | 0 |
| `vmihailenco` | 841.80 | 203.14 | 46 | 23 |
| `shamaton_v2` | 280.50 | 609.56 | 72 | 2 |
| `ugorji` | 250.50 | 682.74 | 0 | 0 |
| `tinylib_Msgp` | 108.10 | 1581.85 | 0 | 0 |

#### `StreamDomainStruct` Decode (opaque `io.Reader`)

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya_Reflect` | 284.80 | 600.38 | 80 | 3 |
| `itsmontoya_Typed` | 323.50 | 528.59 | 80 | 7 |
| `vmihailenco` | 550.10 | 310.85 | 80 | 7 |
| `shamaton_v2` | 697.50 | 245.16 | 328 | 26 |
| `ugorji` | 634.70 | 269.40 | 633 | 7 |
| `tinylib_Msgp` | 211.60 | 807.99 | 80 | 7 |

### Slices

#### `[]int64` (128 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 202.40 | 2850.76 | 24 | 1 |
| `vmihailenco` | 1922.00 | 300.20 | 24 | 1 |
| `shamaton` | 651.40 | 885.81 | 712 | 3 |
| `ugorji` | 617.80 | 933.95 | 24 | 1 |
| `tinylib_Msgp` | 274.00 | 2106.00 | 0 | 0 |

#### `[]int64` (128 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 235.40 | 2450.93 | 0 | 0 |
| `vmihailenco` | 2853.00 | 202.22 | 24 | 1 |
| `shamaton` | 556.30 | 1037.19 | 1080 | 3 |
| `ugorji` | 488.00 | 1182.47 | 0 | 0 |
| `tinylib_Msgp` | 257.40 | 2241.34 | 0 | 0 |

#### `[]string` (64 items) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 153.20 | 9627.52 | 24 | 1 |
| `vmihailenco` | 399.80 | 3689.72 | 24 | 1 |
| `shamaton` | 316.10 | 4665.72 | 1608 | 3 |
| `ugorji` | 380.00 | 3881.66 | 24 | 1 |
| `tinylib_Msgp` | 176.00 | 8381.22 | 0 | 0 |

#### `[]string` (64 items) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 456.80 | 3228.68 | 1408 | 1 |
| `vmihailenco` | 1121.00 | 1315.28 | 1536 | 64 |
| `shamaton` | 815.60 | 1808.51 | 2744 | 67 |
| `ugorji` | 907.90 | 1624.56 | 1536 | 64 |
| `tinylib_Msgp` | 578.60 | 2549.28 | 1536 | 64 |

### Maps

#### `map[string]int64` (32 entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 327.40 | 1463.13 | 0 | 0 |
| `vmihailenco` | 1962.00 | 244.16 | 768 | 64 |
| `shamaton` | 649.60 | 737.43 | 528 | 2 |
| `ugorji` | 661.20 | 724.48 | 96 | 1 |
| `tinylib_Msgp` | 336.10 | 1425.27 | 0 | 0 |

#### `map[string]int64` (32 entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 584.30 | 819.76 | 288 | 1 |
| `vmihailenco` | 3210.00 | 149.20 | 1280 | 96 |
| `shamaton` | 935.70 | 511.89 | 2424 | 37 |
| `ugorji` | 1373.00 | 348.78 | 512 | 32 |
| `tinylib_Msgp` | 703.60 | 680.76 | 512 | 32 |

#### `map[string]any` (16 mixed entries) Encode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 199.80 | 925.81 | 0 | 0 |
| `vmihailenco` | 350.60 | 527.62 | 0 | 0 |
| `shamaton` | 1375.00 | 134.51 | 2192 | 40 |
| `ugorji` | 261.10 | 708.64 | 0 | 0 |
| `tinylib_Msgp` | 216.10 | 855.94 | 0 | 0 |

#### `map[string]any` (16 mixed entries) Decode

| Implementation | ns/op | MB/s | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `itsmontoya` | 427.40 | 432.86 | 232 | 10 |
| `vmihailenco` | 819.70 | 225.70 | 1496 | 33 |
| `shamaton` | 1541.00 | 120.04 | 800 | 62 |
| `ugorji` | 1601.00 | 115.52 | 336 | 36 |
| `tinylib_Msgp` | 512.60 | 360.88 | 272 | 29 |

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
