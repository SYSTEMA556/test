// main_test.go
package main

import "testing"

func TestDummy(t *testing.T) {
  go func() {}()
}
