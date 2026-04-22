package main

import (
	"fmt"
)

func main() {
	fmt.Println("Welcome in the interfaces chapter!")

	c := contractor{
		name:         "Maxence",
		hourlyPay:    2,
		hoursPerYear: 1000,
	}

	ft := fullTime{
		name:   "Alex",
		salary: 3500,
	}

	printEmployeeInfo(c)
	printEmployeeInfo(ft)

	e := email{
		isSubscribed: false,
		body:         "Hey Mel I am in love with u",
	}

	printExpense(e)
	printFormat(e)
}

func printEmployeeInfo(e employee) {
	name := e.getName()
	salary := e.getSalary()

	fmt.Printf("%v earns %v\n", name, salary)
}

type employee interface {
	getName() string
	getSalary() int
}

type contractor struct {
	name         string
	hourlyPay    int
	hoursPerYear int
}

type fullTime struct {
	name   string
	salary int
}

func (c contractor) getName() string {
	return c.name
}

func (c contractor) getSalary() int {
	return c.hoursPerYear * c.hourlyPay
}

func (ft fullTime) getName() string {
	return ft.name
}

func (ft fullTime) getSalary() int {
	return ft.salary
}

type expense interface {
	cost() int
}

type formatter interface {
	format() string
}

type email struct {
	isSubscribed bool
	body         string
}

func (e email) cost() int {
	total := 0

	if e.isSubscribed {
		total = 2 * len(e.body)
	} else {
		total = 5 * len(e.body)
	}

	return total
}

func (e email) format() string {
	str := ""

	if e.isSubscribed {
		str = fmt.Sprintf("'%v' | Subscribed", e.body)
	} else {
		str = fmt.Sprintf("'%v' | Not Subscribed", e.body)
	}

	return str
}

func printExpense(e expense) {
	cost := e.cost()

	fmt.Printf("This expense is %v$\n", cost)
}

func printFormat(f formatter) {
	format := f.format()

	fmt.Println(format)
}
