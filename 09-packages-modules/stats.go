package packagesmodules

import (
	"fmt"

	"github.com/suggejimood/go-learning-journey/09-packages-modules/mathx"
)

func Report(nums ...int) string {
	avg, err := mathx.Average(nums...)
	if err != nil {
		return "rapor oluşturulamadı: " + err.Error()
	}
	return describe(mathx.Sum(nums...), avg)
}

func describe(sum int, avg float64) string {
	return fmt.Sprintf("toplam %d, ortalama %.2f", sum, avg)
}
