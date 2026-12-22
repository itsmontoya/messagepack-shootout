package shootout

import "fmt"

func makeSmallStructFixture() (out SmallStruct) {
	return SmallStruct{
		ID:     -420001928374,
		Count:  9876543210,
		Score:  99.875,
		Active: true,
		Name:   "widget-alpha-9000",
		Code:   "US-WEST-2",
	}
}

func makeDomainStructFixture() (out DomainStruct) {
	return DomainStruct{
		ID:       1048576991234,
		UserID:   -900123456,
		Amount:   149.95,
		Verified: true,
		Region:   "us-east-1",
		Tags:     []string{"priority", "express", "insured", "verified-buyer", "promo-2026"},
		Meta: MetaStruct{
			Source:  "checkout-service",
			Version: 42,
			Retry:   false,
		},
	}
}

func makeSliceInt64Fixture() (out []int64) {
	out = make([]int64, 128)
	for i := range out {
		if i%3 == 0 {
			out[i] = -int64(i)*1024 - 17
		} else {
			out[i] = int64(i)*2048 + 31
		}
	}

	return out
}

func makeSliceStringFixture() (out []string) {
	out = make([]string, 64)
	for i := range out {
		out[i] = fmt.Sprintf("item-%03d-segment-alpha", i)
	}

	return out
}

func makeMapStringInt64Fixture() (out map[string]int64) {
	out = make(map[string]int64, 32)
	for i := 0; i < 32; i++ {
		out[fmt.Sprintf("metric_%02d", i)] = int64(i-10) * 100003
	}

	return out
}

func makeMapStringAnyFixture() (out map[string]any) {
	return map[string]any{
		"id":       int64(123456789),
		"neg":      int64(-98765),
		"small":    int64(42),
		"zero":     int64(0),
		"score":    float64(3.14159265),
		"ratio":    float64(0.25),
		"active":   true,
		"archived": false,
		"name":     "shootout-payload",
		"region":   "eu-central-1",
		"status":   "completed",
		"note":     "",
		"empty":    nil,
		"count":    int64(512),
		"version":  int64(7),
		"tag":      "benchmark",
	}
}
