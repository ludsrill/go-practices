package main
 
import (
	"fmt"
)

func GenDisplaceFn(displacement float64, velocity float64, acceleration float64) (func(float64) float64) {

	return func(time float64) float64 {
		return 0.5 * acceleration * time * time + velocity * time + displacement
	}

}


func main() {
	var initialDisplacement float64
	var initialAcceleration float64
	var initialVelocity float64
	var time float64

	fmt.Println("Introduce el desplazamiento inicial")
	fmt.Scan(&initialDisplacement)

	fmt.Println("Introduce el velocidad inicial")
	fmt.Scan(&initialVelocity)

	fmt.Println("Introduce el acelearcion inicial")
	fmt.Scan(&initialAcceleration)

	fmt.Println("Introduce el time inicial")
	fmt.Scan(&time)

	calculation := GenDisplaceFn(initialDisplacement, initialVelocity, initialAcceleration)
	fmt.Println(calculation(time))

}