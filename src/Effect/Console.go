package console

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

var indentation int32 = 0

func getIndent() string {
	ind := atomic.LoadInt32(&indentation)
	if ind < 0 {
		ind = 0
	}
	return strings.Repeat("  ", int(ind))
}

func Log(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func Warn(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func Error(s string) {
	fmt.Fprintf(os.Stderr, "%s%s\n", getIndent(), s)
}

func Info(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func Debug(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func Time(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func TimeLog(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func TimeEnd(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
}

func Clear() {}

func Group(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
	atomic.AddInt32(&indentation, 1)
}

func GroupCollapsed(s string) {
	fmt.Printf("%s%s\n", getIndent(), s)
	atomic.AddInt32(&indentation, 1)
}

func GroupEnd() {
	ind := atomic.LoadInt32(&indentation)
	if ind > 0 {
		atomic.AddInt32(&indentation, -1)
	}
}
