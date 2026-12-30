package main
import ("bufio"; "fmt"; "os"; "strings"; "time")
func main() {
	f, err := os.Open(os.Args[1])
	if err != nil { os.Exit(1) }
	defer f.Close()
	ts := time.Now().UTC().Format(time.RFC3339)
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if s := strings.TrimSpace(sc.Text()); strings.HasPrefix(s, "- ") {
			fmt.Printf("%s %s\n", ts, strings.TrimPrefix(s, "- "))
		}
	}
}