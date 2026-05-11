package main
import ("fmt";"os";"path/filepath";"sort";"strings")
func main() {
	root := "."
	if len(os.Args) > 1 { root = os.Args[1] }
	extData := make(map[string]struct{ files, blanks, comments, code int })
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() { return nil }
		ext := strings.ToLower(filepath.Ext(path))
		if ext == "" { ext = "(no ext)" }
		data, err := os.ReadFile(path)
		if err != nil { return nil }
		text := string(data)
		e := extData[ext]
		e.files++
		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" { e.blanks++ }
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "--") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
				e.comments++
			}
		}
		e.code = countLines(text) - e.blanks
		extData[ext] = e
		return nil
	})
	// Sort by code lines desc
	type stat struct{ ext string; files, blanks, comments, code int }
	var stats []stat
	for ext, d := range extData { stats = append(stats, stat{ext, d.files, d.blanks, d.comments, d.code}) }
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].code != stats[j].code { return stats[i].code > stats[j].code }
		return stats[i].ext < stats[j].ext
	})
	var totalFiles, totalBlanks, totalComments, totalCode int
	fmt.Println(`{"root":"`+root+`","languages":[`)
	for i, s := range stats {
		if i > 0 { fmt.Println(",") }
		fmt.Printf(`{"ext":"%s","files":%d,"blank":%d,"comment":%d,"code":%d}`, s.ext, s.files, s.blanks, s.comments, s.code)
		totalFiles += s.files; totalBlanks += s.blanks; totalComments += s.comments; totalCode += s.code
	}
	fmt.Println(`],"total":{"files":`+fmt.Sprint(totalFiles)+`,"blank":`+fmt.Sprint(totalBlanks)+`,"comment":`+fmt.Sprint(totalComments)+`,"code":`+fmt.Sprint(totalCode)+`}}`)
}
func countLines(s string) int {
	if s == "" { return 0 }
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") { n++ }
	return n
}
