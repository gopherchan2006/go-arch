package main

import (
	"errors"
	"strings"
)

type Stage func(s string) (string, error)

type Pipeline struct {
	stages []Stage
}

func NewPipeline(stages ...Stage) Pipeline {
	return Pipeline{stages: stages}
}

func (p Pipeline) Run(input string) (string, error) {
	v := input
	for _, s := range p.stages {
		var err error
		v, err = s(v)
		if err != nil {
			return "", err
		}
	}
	return v, nil
}

var ErrEmptyInput = errors.New("pipeline: input must not be empty")

func StageValidate(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", ErrEmptyInput
	}
	return s, nil
}

func StageTrimSpace(s string) (string, error) {
	return strings.TrimSpace(s), nil
}

func StageToUpper(s string) (string, error) {
	return strings.ToUpper(s), nil
}

func StageReplace(old, new string) Stage {
	return func(s string) (string, error) {
		return strings.ReplaceAll(s, old, new), nil
	}
}
