package core

import "fmt"

// HumanSize formata bytes em unidade legível (B, KB, MB, GB, TB, PB).
func HumanSize(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	size := float64(n)
	for _, unit := range units {
		if size < 1024 || unit == "PB" {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.1f %s", size, unit)
		}
		size /= 1024
	}
	return fmt.Sprintf("%.1f PB", size)
}
