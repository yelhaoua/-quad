package piscine

import "github.com/01-edu/z01"

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	// First line
	for i := 1; i <= x; i++ {
		if i == 1 {
			z01.PrintRune('A')
		} else if i == x {
			z01.PrintRune('C')
		} else {
			z01.PrintRune('B')
		}
	}
	z01.PrintRune('\n')

	// Second line
	for j := 1; j <= y-2; j++ {
		for i := 1; i <= x; i++ {
			if i == 1 || i == x {
				z01.PrintRune('B')
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}

	// Last line
	if y > 1 {
		for i := 1; i <= x; i++ {
			if i == 1 {
				z01.PrintRune('C')
			} else if i == x {
				z01.PrintRune('A')
			} else {
				z01.PrintRune('B')
			}
		}
		z01.PrintRune('\n')

	}
}
