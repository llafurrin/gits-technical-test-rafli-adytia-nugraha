package main

import (
  "fmt"
  "strings"
  "strconv"
)

// a000124 menghitung Lazy Caterer's Sequence
// Rumus: f(i) = i*(i+1)/2 + 1, untuk i = 0 sampai n-1
func a000124(n int) string {
  result := []string{}
  for i := 0; i < n; i++ {
    val := (i*(i+1))/2 + 1
    result = append(result, strconv.Itoa(val))
  }
  return strings.Join(result, "-")
}

func main() {
  // 3 pemanggilan fungsi dengan input berbeda
  fmt.Printf("Input: 7  → Output: %s\n", a000124(7))
  fmt.Printf("Input: 5  → Output: %s\n", a000124(5))
  fmt.Printf("Input: 10 → Output: %s\n", a000124(10))
}