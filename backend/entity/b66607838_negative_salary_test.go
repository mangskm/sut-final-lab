package entity

import (
	"testing"

	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestEmployeesgnamefail(t *testing.T) {
	g := NewGomegaWithT(t)

	employees := Employees{
		Name:         "seksan namnu",
		Salary:       1000,
		EmployeeCode: "7896",
	}
	ok, err := govalidator.ValidateStruct(employees)

	// คาดหวัง: ไม่ผ่าน (false) และเจอ Error message ที่กำหนด
	g.Expect(ok).To(BeFalse())
	g.Expect(err).ToNot(BeNil())
	g.Expect(err.Error()).To(ContainSubstring("Invalid Student ID format"))
}
