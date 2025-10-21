// Пакет test содержит некоторые простые утилиты для более читаемых тестов.

package test

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Assert завершает тест неудачей, если условие ложно.
func Assert(tb testing.TB, condition bool, msg string, v ...interface{}) {
	if !condition {
		_, file, line, _ := runtime.Caller(1)
		fmt.Printf("\033[31m%s:%d: "+msg+"\033[39m\n\n", append([]interface{}{filepath.Base(file), line}, v...)...)
		tb.FailNow()
	}
}

// Ok завершает тест неудачей, если err не равен nil.
func Ok(tb testing.TB, err error) {
	if err != nil {
		_, file, line, _ := runtime.Caller(1)
		fmt.Printf("\033[31m%s:%d: неожиданная ошибка: %s\033[39m\n\n", filepath.Base(file), line, err.Error())
		tb.Error(err)
	}
}

// Equals завершает тест неудачей, если exp не равен act.
func Equals(tb testing.TB, exp, act interface{}, options ...cmp.Option) {
	if !cmp.Equal(exp, act, options...) {
		_, file, line, _ := runtime.Caller(1)
		fmt.Printf("\033[31m%s:%d:\n\n\tожидалось: %#v\n\n\tполучено: %#v\033[39m\n\n", filepath.Base(file), line, exp, act)
		tb.FailNow()
	}
}
