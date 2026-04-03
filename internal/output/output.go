package output

import (
	"fmt"
	"os"
)

var noColor = os.Getenv("NO_COLOR") != ""

func Ok(msg string)   { printColored("\u2713", "\033[32m", msg) }
func Err(msg string)  { printColored("\u2717", "\033[31m", msg) }
func Info(msg string) { printColored("\u2192", "\033[34m", msg) }
func Warn(msg string) { printColored("!", "\033[33m", msg) }

func printColored(prefix, color, msg string) {
	if noColor {
		fmt.Fprintf(os.Stderr, "%s %s\n", prefix, msg)
		return
	}
	fmt.Fprintf(os.Stderr, "%s%s\033[0m %s\n", color, prefix, msg)
}
