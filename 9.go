package main

import "fmt"

type Employee struct {
	ID       int
	Name     string
	Position string
	Salary   float64
}

type Department struct {
	Name      string
	Employees []Employee
}

func (d *Department) AddEmployee(emp Employee) {
	d.Employees = append(d.Employees, emp)
}

func (d *Department) RemoveEmployee(id int) {
	for i, emp := range d.Employees {
		if emp.ID == id {
			d.Employees = append(d.Employees[:i], d.Employees[i+1:]...)
			return
		}
	}
}

func (d *Department) CalculateSalaryFund() float64 {
	total := 0.0
	for _, emp := range d.Employees {
		total += emp.Salary
	}
	return total
}

func (d *Department) GetEmployeesByPosition(position string) []Employee {
	var result []Employee
	for _, emp := range d.Employees {
		if emp.Position == position {
			result = append(result, emp)
		}
	}
	return result
}

func main() {
	dept := Department{Name: "IT отдел"}

	dept.AddEmployee(Employee{ID: 1, Name: "Владислав Владиславов", Position: "разработчик", Salary: 80000})
	dept.AddEmployee(Employee{ID: 2, Name: "Валерий Валерич", Position: "разработчик", Salary: 85000})
	dept.AddEmployee(Employee{ID: 3, Name: "Анастасия Иоановна", Position: "менеджер", Salary: 70000})

	fmt.Printf("Зарплатный фонд отдела '%s': %.2f руб\n", dept.Name, dept.CalculateSalaryFund())

	developers := dept.GetEmployeesByPosition("разработчик")
	fmt.Println("Разработчики:")
	for _, emp := range developers {
		fmt.Printf("- %s: %.2f руб\n", emp.Name, emp.Salary)
	}

	dept.RemoveEmployee(2)

	fmt.Printf("\nЗарплатный фонд после удаления: %.2f руб\n", dept.CalculateSalaryFund())
}
