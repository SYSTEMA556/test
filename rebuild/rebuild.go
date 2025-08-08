// rebuild.go
package main
import (
  "net/http"
  "os/exec"
)
func handler(w http.ResponseWriter, r *http.Request) {
  go exec.Command("pnpm", "run", "build").Start()
  w.Write([]byte("Rebuild triggered"))
}
func main() {
  http.HandleFunc("/webhook", handler)
  http.ListenAndServe(":8080", nil)
}
