//go:build mage

package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

type Test mg.Namespace

func (Test) Unit() error {
	return sh.RunV("gotestsum", "--format", "testdox", "--", "-short", "./...")
}

func (Test) Integration() error {
	return sh.RunV("gotestsum", "--format", "testdox", "./...")
}

func (Test) Watch() error {
	sh.RunV("gotestsum", "--format", "testdox", "./...")
	return sh.RunV("gotestsum", "--watch", "--format", "testdox", "./...")
}
