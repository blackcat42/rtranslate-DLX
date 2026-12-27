package cli_service
import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"errors"
	//"math"
	//"github.com/k0kubun/pp/v3"
	"github.com/blackcat42/rtranslate-DLX/translate"
)


var (
	reSrcLang     = regexp.MustCompile(`<SRC_LANG=(..|...)>`)
	reSrcLangAuto = regexp.MustCompile(`<SRC_LANG=auto>`)
	reTargetLang  = regexp.MustCompile(`<TARGET_LANG=(..|...)>`)
	reSrcID       = regexp.MustCompile(`<SRC_ID=(\d+)>`)
	reLineBreak = regexp.MustCompile(`\r\n|\r|\n`)
)

type request struct {
	text       string
	srcLang    *string
	targetLang *string
	srcID      *string
	autodetect bool
}

func Run() {
	// defer func() {
	// 	if err := translate.PersistState(); err != nil {
	// 		fmt.Fprintln(os.Stderr, "dlx: persist state:", err)
	// 	}
	// }()
	
	langSrc, langTarget := "auto", "ru"
	proxyUrl := ""

	args := parseArgs(os.Args[1:])

	if value := args["--src"]; value != "" {
		langSrc = value
	}
	if value := args["--target"]; value != "" {
		langTarget = value
	}
	langSrc, langTarget = strings.ToLower(langSrc), strings.ToLower(langTarget)

	if value := args["--proxy"]; value != "" {
		proxyUrl = value
	}

	// in := bufio.NewScanner(os.Stdin)
	// in.Buffer(make([]byte, 0, 64*1024), math.MaxInt)
	// for in.Scan() {
	// 	res := handleLine(in.Text(), langSrc, langTarget, proxyUrl)
	// 	writeLine(res)
	// }
	// if err := in.Err(); err != nil {
	// 	serviceError(err)
	// }
	// _ = translate.PersistState()

	r := bufio.NewReader(os.Stdin)
	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		serviceError(err)
		return
	}
	if err == io.EOF {
		if line == "" {
			return
		}
	}
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")

	res := handleLine(line, langSrc, langTarget, proxyUrl)
	writeLine(res)
	_ = translate.PersistState()
}

func parseArgs(args []string) map[string]string {
	params := make(map[string]string)
	for _, arg := range args {
		name, value, _ := strings.Cut(arg, "=")
		if strings.Contains(value, "=") {
			value = ""
		}
		params[name] = value
	}
	return params
}

func handleLine(data, langSrc, langTarget, proxyUrl string) string {
	req := parseRequest(data)

	srcID := "0"

	if req.srcID != nil {
		srcID = *req.srcID
		//os.Exit(53)
	}

	texts := []string{req.text}
	tagHandling := "html"
	
	if req.srcLang != nil {
		langSrc = *req.srcLang
	}
	if req.targetLang != nil {
		langTarget = *req.targetLang
	}
	if req.autodetect {
		langSrc = "auto"
	}
	
	result, err := translate.TranslateByDLX(langSrc, langTarget, texts, tagHandling, proxyUrl, "")
	
	if err != nil {
		e_str := fmt.Sprintf("<RT_ERROR>Error: %s</RT_ERROR>", err)
		//serviceError(fmt.Errorf("code: %d, message: %s", result.Code, result.Message ))
		return e_str
	}

	if result.Code == http.StatusOK {
		src := result.SourceLang
		//target := result.TargetLang
		text := strings.Join(result.Data, "\n")
		// {
		// 	"code":         http.StatusOK,
		// 	"id":           result.ID,
		// 	"alternatives": result.Alternatives,
		// 	"source_lang":  result.SourceLang,
		// 	"target_lang":  result.TargetLang,
		// 	"method":       result.Method,
		// }

		//pp.Print(result)		
		output := "<SRC_ID=" + srcID + ">" + 
		"<DETECTED_LANG=" + src + 
		">" + text

		return reLineBreak.ReplaceAllString(output, "<ENDOFLINE>")
	} else {
		e_str := fmt.Sprintf("<RT_ERROR>Error (code: %d, message: %s)</RT_ERROR>", result.Code, result.Message)
		//serviceError(fmt.Errorf("code: %d, message: %s", result.Code, result.Message ))
		return e_str
	}
}

func parseRequest(data string) request {
	data = strings.Replace(data, "<ENDOFLINE>", "\n", -1)

	var req request
	if stripped, value, found := takeTag(reSrcLang, data); found {
		data, req.srcLang = stripped, &value
	}
	if stripped, _, found := takeTag(reSrcLangAuto, data); found {
		data, req.autodetect = stripped, true
	}
	if stripped, value, found := takeTag(reTargetLang, data); found {
		data, req.targetLang = stripped, &value
	}
	if stripped, value, found := takeTag(reSrcID, data); found {
		data, req.srcID = stripped, &value
	}
	req.text = data
	return req
}

func takeTag(re *regexp.Regexp, data string) (stripped, value string, found bool) {
	match := re.FindStringSubmatch(data)
	if match == nil {
		return data, "", false
	}
	if len(match) > 1 {
		value = match[1]
	}
	return strings.Replace(data, match[0], "", 1), value, true
}


func writeLine(s string) {
	if _, err := io.WriteString(os.Stdout, s+"\n"); err != nil {
		serviceError(err)
	}
}

func serviceError(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(53)
}
