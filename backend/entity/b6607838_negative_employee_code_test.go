package entity

import (
	"testing"

	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)
func TestEmployeesgcodefail(t *testing.T) {
	g := NewGomegaWithT(t)

	employees := Employees{
		Name:         "seksan namnu",
		Salary:       15000,
		EmployeeCode: "789gfdgdfgd6",
	}
	ok, err := govalidator.ValidateStruct(employees)

	g.Expect(ok).To(BeFalse())
	g.Expect(err).ToNot(BeNil())
	g.Expect(err.Error()).To(ContainSubstring("EmployeeCode must be 2 uppercase English letters (A-Z) followed by ‘-’ and 4 digits (0-9)"))
}

