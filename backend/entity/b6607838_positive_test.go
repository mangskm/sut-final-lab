package entity

import (
	"testing"

	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestStudentProfileCorrect(t *testing.T) {
	g := NewGomegaWithT(t)

	employees := Employees{
		Name:         "seksan namnu",
		Salary:       17000,
		EmployeeCode: "7896",
	}

	ok, err := govalidator.ValidateStruct(employees)

	if !ok {
		t.Errorf("Validation failed: %v", err)
	}

	g.Expect(ok).To(BeTrue())//
	g.Expect(err).To(BeNil())
}
