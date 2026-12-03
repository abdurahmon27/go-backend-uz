package dsa

import "testing"

var productSink []int

// Chiqishni tirik saqlab, unga bitta slice ajratilishini tekshiramiz.
func TestProductStorage(t *testing.T) {
	for _, n := range []int{64, 128, 256, 512, 1024, 2048, 4096} {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = 1
		}
		allocs := testing.AllocsPerRun(20, func() { productSink = productExceptSelf(nums) })
		t.Logf("n=%d: %.0f ajratish (chiqish sliceʼi)", n, allocs)
		if allocs > 1 {
			t.Fatalf("n=%d: yordamchi slice ajratilgan, %.0f ajratish qaytdi", n, allocs)
		}
	}
}
