package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)
var reg = regexp.MustCompile(`\/(history|default|newold)`)
var tpl *template.Template
type Page struct {
	Day string
	Lection template.HTML
	Type string
	Recite string
}
// 传递给处理函数的信息，根据此结构确定要读取哪个文件
type schemeType struct {
	TypeName string
	File string
}

func init() {
	tpl = template.Must(template.ParseFiles("index.html"))
}

func main() {
	port := flag.String("p", "8888", "-p port")
	flag.Parse()
	p := ":" + *port

	plan1 := schemeType{
		"年代顺序全年读经计划",
		"sortedByHistory.json",
	}
	plan2 := schemeType{
		"圣经顺序全年读经计划",
		"sortedByDefault.json",
	}
	plan3 := schemeType{
		"新旧约对照全年读经计划",
		"sortedByNewOld.json",
	}

	http.HandleFunc("/history", logHandle(handle, &plan1))
	http.HandleFunc("/default", logHandle(handle, &plan2))
	http.HandleFunc("/newold", logHandle(handle, &plan3))
	fmt.Println("server is running.")
	if err := http.ListenAndServe(p, nil); err != nil {
		fmt.Printf("ListenAndServe error: %v\n", err.Error())
	}
}

// 获取当天是当年的第几天
func dayth() int {
	t := time.Now()
	i := t.YearDay()
	return i
}

func handle(w http.ResponseWriter, r *http.Request, p *schemeType) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	path := reg.FindStringSubmatch(r.URL.Path)
	if path == nil {
		http.NotFound(w, r)
		return
	}
	// 读取本地json文件
	slice := jsonSlice(p.File)
	recite := jsonSlice("reciteEveryday.json")

	// 将当天数据写入响应
	index := dayth() - 1
	// 创建数据结构
	data := &Page{
		Day: time.Now().Format("2006-01-02"),
		Lection: template.HTML(string(strings.Replace(slice[index], ",", "<br>", -1))),
		Recite: string(recite[index]),
		Type: p.TypeName,
	}
	err := tpl.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		fmt.Printf("Error: %v\n", err.Error())
	}
}

func jsonSlice(file string) []string {
	lectionObj, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("ReadFile error: %v\n", err.Error())
	}

	var slice []string
	err = json.Unmarshal(lectionObj, &slice)
	if err != nil {
		fmt.Printf("Unmarshel error: %v\n", err.Error())
	}
	return slice
}

func logHandle(f func(http.ResponseWriter, *http.Request, *schemeType), p *schemeType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Fprintf(w, "logHandle error: %v", err)
			}
		}()

		f(w, r, p)
	}
}