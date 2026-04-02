package main

import "fmt"

func isValidNumber(s string, i int) bool {
	if i == len(s) {
		return true
	}
	if s[i] < '0' || s[i] > '9' {
		return false
	}
	return isValidNumber(s, i+1)
}

func countChanges(s []byte, i, j int) int {
	if i >= j {
		return 0
	}
	changes := 0
	if s[i] != s[j] {
		changes = 1
	}
	return changes + countChanges(s, i+1, j-1)
}

func buildPalindrome(s []byte, i, j, k int, pass int) ([]byte, int) {
	if i > j {
		return s, k
	}
	if pass == 1 {
		if s[i] != s[j] {
			if k <= 0 {
				return s, -1
			}
			if s[i] > s[j] {
				s[j] = s[i]
			} else {
				s[i] = s[j]
			}
			k--
		}
		return buildPalindrome(s, i+1, j-1, k, pass)
	}

	if i == j {
		if k > 0 {
			s[i] = '9'
		}
		return s, k
	}
	if s[i] != '9' && k >= 2 {
		s[i] = '9'
		s[j] = '9'
		k -= 2
	}
	return buildPalindrome(s, i+1, j-1, k, pass)
}

func highestPalindrome(str string, k int) string {
	if !isValidNumber(str, 0) {
		return "-1"
	}

	s := []byte(str)
	n := len(s)

	if countChanges(s, 0, n-1) > k {
		return "-1"
	}

	s, k = buildPalindrome(s, 0, n-1, k, 1)
	if k == -1 {
		return "-1"
	}

	s, _ = buildPalindrome(s, 0, n-1, k, 2)
	return string(s)
}

func main() {
	fmt.Println(highestPalindrome("3943", 1))
	fmt.Println(highestPalindrome("932239", 2))
	fmt.Println(highestPalindrome("5475", 2))
}