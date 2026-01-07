package entity

type Employees struct {
	Name         string  `valid:"stringlength(2|80)~Name is in length"`
	Salary       float64 `valid:"range(15000|200000)~Salary must be between 15000 and 200000"`
	EmployeeCode string  `valid:"stringlength(0|6)~EmployeeCode must be 2 uppercase English letters (A-Z) followed by ‘-’ and 4 digits (0-9)"`//ทำไม่เป็นครับ
}
