package helpers

import "fmt"


type CircleResults struct{
		Length float64
		Square float64
		Volume float64
	}


func GetCircleLength(radius int) (float64,error){
	pi:=3.14

	if radius<=0{
		return 0, nil
	}

	Length:=2*pi*float64(radius)

	return Length,nil
}

func GetCircleSquare(radius int) (float64,error){
	pi:=3.14
	
	if radius<=0 {
		return 0,nil
	}
	S:=pi*float64(radius)*float64(radius)
	return S,nil
}


func GetCircleVolume(radius int) (float64, error){
	pi:=3.14

	if radius<=0{
		return 0, nil
	}

	radiusCube:=float64(radius)*float64(radius)*float64(radius)

	fmt.Println(radiusCube)
	V:=4*pi*radiusCube/3

	return V,nil
}

