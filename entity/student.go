package entity

import "github.com/asaskevich/govalidator"

type Student struct{
	Name string `valid:"required~Name is required, alpha~Name must contain only letters"`
	Age int `valid:"range(8|110)~Age is required"`
}

func ValidationStudent (student *Student) (bool, error){
	return govalidator.ValidateStruct(student)

}