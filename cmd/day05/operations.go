package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/haasted/adventofcode26/internal/assertions"
	"github.com/haasted/adventofcode26/internal/stringsx"
)

type (
	doFunc func(int) int

	operation interface {
		do(int) int
	}
)

var (
	_ operation = &constantOp{}
	_ operation = &replaceOp{}
	_ operation = &divideOp{}
	_ operation = &multOp{}

	octOp operation = doFunc(func(in int) int {
		octal := strconv.FormatInt(int64(in), 8)
		return stringsx.ToInt(octal)
	})

	bkspOp operation = doFunc(func(in int) int {
		return in / 10
	})
)

func (f doFunc) do(in int) int {
	return f(in)
}

type constantOp struct {
	val int
}

func (op constantOp) do(in int) int {
	if in == 0 {
		return op.val
	}

	return in*10 + op.val
}

type replaceOp struct {
	from, to string
}

func (op replaceOp) do(in int) int {
	s := strings.ReplaceAll(strconv.Itoa(in), op.from, op.to)
	return stringsx.ToInt(s)
}

type divideOp struct {
	divisor int
}

func (op divideOp) do(in int) int {
	return in / op.divisor
}

type multOp struct {
	mult int
}

func (op multOp) do(in int) int {
	return op.mult * in
}

func execute(ops ...operation) (val int) {
	for _, op := range ops {
		val = op.do(val)
	}
	return
}

func parseProgram(program string) (ops []operation) {
	if strings.TrimSpace(program) == "" {
		return
	}

	for i := range strings.SplitSeq(program, " ") {
		ops = append(ops, parseOperation(i))
	}
	return
}

func parseOperation(instruction string) operation {
	switch instruction {
	case "[oct]":
		return octOp
	case "[bksp]":
		return bkspOp
	}

	if strings.HasPrefix(instruction, "[*") {
		return &multOp{getInteger(instruction)}
	}

	if strings.HasPrefix(instruction, "[/") {
		return &divideOp{getInteger(instruction)}
	}

	if matched, _ := regexp.MatchString(`\[\d+\]`, instruction); matched {
		s := strings.Trim(instruction, "[]")
		i, err := strconv.Atoi(s)
		assertions.NoErr(err)
		return &constantOp{i}
	}

	if matched, _ := regexp.MatchString(`\[\d+->\d\]`, instruction); matched {
		s := strings.Trim(instruction, "[]")
		from, to, success := strings.Cut(s, "->")
		assertions.True(success)
		return &replaceOp{from, to}
	}

	panic(fmt.Sprintf("Unable to parse instruction %s", instruction))
}

func getInteger(instruction string) int {
	s := strings.Trim(instruction, "[/*]")
	return stringsx.ToInt(s)
}
