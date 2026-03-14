package main

import (
	"strconv"
)

func bad1() error {
	x := 42?
	_ = x
	return nil
}

func isValid(s string) bool {
	return len(s) > 0 
}

func bad2() error {
	v := isValid("hello")?
	_ = v
	return nil
}

func bad3() {
	_ = strconv.Atoi("8080")?
}