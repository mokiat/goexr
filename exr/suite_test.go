package exr_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestEXR(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "EXR Suite")
}
