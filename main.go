package main
import (
  "bufio"; "fmt"; "os"; "time"
)
func main(){ if len(os.Args)<2 { fmt.Println("usage: log-streaming-tool <file>"); return }; f:=os.Args[1]; pos:=int64(0); for { file,_:=os.Open(f); file.Seek(pos,0); s:=bufio.NewScanner(file); for s.Scan(){ fmt.Println(s.Text()) }; p,_:=file.Seek(0,1); pos=p; file.Close(); time.Sleep(time.Second) } }
