package validation_test

import(
	"testing"
	. "github.com/onsi/gomega"
	"github.com/peraponglim1125/Pre10/entity"
)

func TestValid (t *testing.T){
	g := NewGomegaWithT(t)
	student := entity.Student{
		Name: "John",
		Age: 20,
	}
	ok, err := entity.ValidationStudent(&student)
	g.Expect(ok).To(BeTrue())
	g.Expect(err).To(BeNil())
}

func TestInValidName (t *testing.T){
	t.Run(`Name is required`, func(t *testing.T){
	    g := NewGomegaWithT(t)
		student := entity.Student{
			Name: "",
			Age: 20,
		}
		ok, err := entity.ValidationStudent(&student)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("Name is required"))
	})
	t.Run(`Name must contain only letters`, func(t *testing.T){
	    g := NewGomegaWithT(t)
		student := entity.Student{
			Name: "John4567",
			Age: 20,
		}
		ok, err := entity.ValidationStudent(&student)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("Name must contain only letters"))
	})
	
}
func TestInValidAge(t *testing.T){
	g := NewGomegaWithT(t)
	student := entity.Student{
		Name: "John",
		Age: 5,
	}
	ok, err := entity.ValidationStudent(&student)
	g.Expect(ok).To(BeFalse())
	g.Expect(err.Error()).To(Equal("Age is required"))
}