package main

import (
	"fmt"
	"log"
	"runtime"

	"TestProject2/src/graphics"
	"TestProject2/src/helpers"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
    runtime.LockOSThread()

    // Ввод радиуса
    var radius int
    var screenWidth, screenHeight int

    fmt.Printf("Enter the screen-width:")
    fmt.Scan(&screenWidth)

    fmt.Printf("Enter the screen-height:")
    fmt.Scan(&screenHeight)
    

    fmt.Print("Enter radius: ")

    _, err := fmt.Scan(&radius)

    if err != nil {
        log.Fatal("Invalid input: ", err)
    }

    if radius <= 0 {
        log.Fatal("Radius must be greater than zero")
    }

    // Вычисления
    length, err := helpers.GetCircleLength(radius)
    if err != nil {
        log.Fatal(err)
    }

    square, err := helpers.GetCircleSquare(radius)
    if err != nil {
        log.Fatal(err)
    }

    volume, err := helpers.GetCircleVolume(radius)
    if err != nil {
        log.Fatal(err)
    }

    // Инициализация окна
    rl.InitWindow(1200, 650, "Circle Calculator")
    defer rl.CloseWindow()

    // Создание viewport
    viewport := graphics.NewViewport(
    int32(screenWidth),
    int32(screenHeight),
)
    defer viewport.Close()

    rl.SetTargetFPS(60)

    // Главный цикл приложения
    for !rl.WindowShouldClose() {

        rl.BeginDrawing()

        rl.ClearBackground(rl.RayWhite)

        // Отрисовка трех областей
        viewport.Draw(
            radius,
            length,
            square,
            volume,
        )

        rl.EndDrawing()
    }
}
