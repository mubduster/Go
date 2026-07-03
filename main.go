package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// CJ
var shift uint8 = 1
var shiftDir uint8 = 1
var hueShift float32 
var dir float32 = 0.4
var R uint8 = 224
var G uint8 = 224
var B uint8 = 224
var bR uint8 = 0
var bG uint8 = 0
var bB uint8 = 0
var gR uint8 = 128
var gG uint8 = 128
var gB uint8 = 128
var shiftBorderColor uint8 = 1
var shiftGridColor uint8 = 1
var shiftBorderDir uint8 = 1
var shiftGridDir uint8 = 1

type physics struct {
	maxSpeed float32
	acceleration float32
	didBounce bool
}

type circle struct {
	speedX float32
	speedY float32
	newSpeedX float32
	newSpeedY float32
	circle rl.Vector2
	circleTrail rl.Vector2
	radius float32
	drag float32 

}

type rectangle struct {
	speedX float32
	speedY float32
	newSpeedX float32
	newSpeedY float32
	x float32
	y float32
	drag float32
}

type gravity struct {
	Rectangle float32
	Circle float32
	Max float32
	grav bool
	force float32
}

type Cursor struct {
	cursorAreaCircle rl.Vector2
	cursor rl.Vector2
	cursorRec bool
	cursorCircle bool
	Zoom float32 
}

var Border rl.Rectangle

func main(){
	
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagWindowMaximized) // Game window customization
	rl.InitWindow(0, 0, "Basic Window") // Open new game window
	
	defer rl.CloseWindow() // Close window when closed or Esc pressed
	
	rl.SetTargetFPS(60)

	const worldWidth float32 = 6500
	const worldHeight float32 = 6500
	
	const gridSpacing float32 = 200
	const padding float32 = 10000
	
	Rectangle := rectangle{x: worldWidth - 200, y: worldHeight - 200, drag: 1100}

	rectangleTexture := rl.LoadTexture("./textures/player.png")
	defer rl.UnloadTexture(rectangleTexture)
	
	var preX float32 = Rectangle.x
	var preY float32 = Rectangle.y
	
	Circle := circle{circle: rl.NewVector2(worldWidth/2, worldHeight -100), circleTrail: rl.NewVector2(worldWidth/2, worldHeight - 100), radius: 100, drag: 250}

	Gravity := gravity{Max: 3000, grav: false, force: 50}

	Physics := physics{maxSpeed: 5000, acceleration: 1500, didBounce: false}

	Cursor := Cursor{ cursorAreaCircle: rl.NewVector2(0,0), cursor: rl.NewVector2(0,0), cursorRec: false, cursorCircle: false, Zoom: 0.8}
	
	for !rl.WindowShouldClose() {   // Game LOOP! <--------
		rl.HideCursor()
		// screen setup ------------------------------------------------------------------------------------------------------------------------------------------
		screenWidth, screenHeight := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
		halfScreenWidth, halfScreenHeight := int32(screenWidth/2), int32(screenHeight/2)
		//--------------------------------------------------------------------------------------------------------------------------------------------------------
		
		dT := rl.GetFrameTime()
		
		// rectangle drag ----------------------------------------------------------------------------------------------------------------------------------------
		if !(rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD)) && !(rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA)) {
			if Rectangle.speedX > 0 {
				Rectangle.speedX -= Rectangle.drag * dT
				if Rectangle.speedX < 0 {
					Rectangle.speedX = 0
				}
				}else if Rectangle.speedX < 0 {
				Rectangle.speedX += Rectangle.drag * dT
				if Rectangle.speedX > 0 {
					Rectangle.speedX = 0
				}
			}
		}
		if !(rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW)) && !(rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS)) {
			if Rectangle.speedY > 0 && !Gravity.grav{
				Rectangle.speedY -= Rectangle.drag * dT
				if Rectangle.speedY < 0 {
					Rectangle.speedY = 0
				}
			}else if Rectangle.speedY < 0 {
				Rectangle.speedY += Rectangle.drag * dT
				if Rectangle.speedY > 0 {
					Rectangle.speedY = 0
				}
			}
		}
		//---------------------------------------------------------------------------------------------------------------------------------------------------------
		// circle drag --------------------------------------------------------------------------------------------------------------------------------------------
		if Circle.speedX > 0 {
			Circle.speedX -= Circle.drag * dT
			if Circle.speedX < 0 {
				Circle.speedX = 0
			}
		}else if Circle.speedX < 0 {
			Circle.speedX += Circle.drag * dT
			if Circle.speedX > 0 {
				Circle.speedX = 0
			}
		}
		if Circle.speedY > 0{
			Circle.speedY -= Circle.drag * dT
			if Circle.speedY < 0 {
				Circle.speedY = 0
			}
		}else if Circle.speedY < 0 {
			Circle.speedY += Circle.drag * dT
			if Circle.speedY > 0 {
				Circle.speedY = 0
			}
		}
		//---------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// movement controls + max movement speed -----------------------------------------------------------------------------------------------------------------
		if (rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW)) && Rectangle.y > 0 && int32(Rectangle.speedY) >= -int32(Physics.maxSpeed) && !Cursor.cursorRec{
			Rectangle.speedY -= Physics.acceleration * dT
		}
		if (rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS)) && Rectangle.y+200 < worldHeight && int32(Rectangle.speedY) <= int32(Physics.maxSpeed) && !Cursor.cursorRec{
			Rectangle.speedY += Physics.acceleration * dT
		}
		if (rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD)) && Rectangle.x+300 < worldWidth && int32(Rectangle.speedX) <= int32(Physics.maxSpeed) && !Cursor.cursorRec{
			Rectangle.speedX += Physics.acceleration * dT
		}
		if (rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA)) && Rectangle.x > 0 && int32(Rectangle.speedX) >= -int32(Physics.maxSpeed) && !Cursor.cursorRec{
			Rectangle.speedX -= Physics.acceleration * dT
		}
		//----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// color shifting ------------------------------------------------------------------------------------------------------------------------------------------
		R ,G ,B = R+shiftDir, G+shiftDir, B+shiftDir
		bR, bG, bB = bR+shiftBorderDir, bG+shiftBorderDir, bB+shiftBorderDir
		gR, gG, gB = gR+shiftGridDir, gG+shiftGridDir, gB+shiftGridDir
		hueShift += dir * dT

		if R >= 225 && G >= 225 && B >= 225 || R <= 0 && G <= 0 && B <= 0 {
			shift += -shiftDir
		}
		if bR >= 225 && bG >= 225 && bB >= 225 || bR <= 0 && bG <= 0 && bB <= 0 {
			shiftBorderColor += -shiftBorderDir
		}
		if gR >= 225 && gG >= 225 && gB >= 225 || gR <= 0 && gG <= 0 && gB <= 0 {
			shiftBorderColor += -shiftBorderDir
		}

		if hueShift >= 360.0 || hueShift <= 0 {
			dir = dir * -dir
		}
		//----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// border collision rectangle ------------------------------------------------------------------------------------------------------------------------------
		if Rectangle.x+300 > worldWidth {
			Rectangle.x = worldWidth - 300
			Rectangle.speedX = Rectangle.speedX * -1
		}else if Rectangle.x < 0 {
			Rectangle.x = 0
			Rectangle.speedX = Rectangle.speedX * -1
		}
		if Rectangle.y+200 > worldHeight{
			Rectangle.y = worldHeight - 200
			Rectangle.speedY = Rectangle.speedY * -0.7
		}else if Rectangle.y < 0 {
			Rectangle.y = 0
			Rectangle.speedY = Rectangle.speedY * -1
		}
		//----------------------------------------------------------------------------------------------------------------------------------------------------------
		// border collision circle ---------------------------------------------------------------------------------------------------------------------------------
		if Circle.circle.X + Circle.radius > worldWidth {
			Circle.circle.X = worldWidth - Circle.radius
			Circle.speedX = Circle.speedX * -1
		}else if Circle.circle.X - Circle.radius < 0 {
			Circle.circle.X = Circle.radius
			Circle.speedX = Circle.speedX * -1
		}else if Circle.circle.Y + Circle.radius > worldHeight {
			Circle.circle.Y = worldHeight - Circle.radius	
			Circle.speedY = Circle.speedY * -1
		}else if Circle.circle.Y - Circle.radius < 0 {
			Circle.circle.Y = Circle.radius
			Circle.speedY = Circle.speedY * -1
		}
		//----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// gravity rectangle ---------------------------------------------------------------------------------------------------------------------------------------
		if (Rectangle.y+20 <= worldHeight && Rectangle.speedY >= -0.5) && !((Rectangle.x + 300 > Circle.circle.X - 10 && Rectangle.x < Circle.circle.X + 10) && (Rectangle.y + 200 > Circle.circle.Y - Circle.radius - 5 && Rectangle.y + 200 < Circle.circle.Y - Circle.radius + 5)) && !Cursor.cursorRec {
			Gravity.grav = true
		}else {
			Gravity.grav = false
		}
		if rl.IsKeyDown(rl.KeyUp){
			Gravity.grav = false
		}
		
		if !rl.IsKeyDown(rl.KeyUp) && !rl.IsKeyDown(rl.KeyW) && Gravity.Rectangle < Gravity.Max && Gravity.grav && Rectangle.speedY < Physics.maxSpeed && !Cursor.cursorRec{
			Gravity.Rectangle += Gravity.force
			Rectangle.speedY += Gravity.Rectangle * dT
		}else if Gravity.Rectangle > (Gravity.Max -1) && Gravity.grav && Rectangle.speedY < Physics.maxSpeed && !rl.IsKeyDown(rl.KeyW){
			Rectangle.speedY += Gravity.Rectangle * dT
		}else if !Gravity.grav{
			Gravity.Rectangle = 0.0
		}
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		// gravity circle -------------------------------------------------------------------------------------------------------------------------------------------
		if !((Circle.circle.X + Circle.radius > Rectangle.x && Circle.circle.X - Circle.radius < Rectangle.x + 300) && (Circle.circle.Y + Circle.radius > Rectangle.y - 10 && Circle.circle.Y + Circle.radius < Rectangle.y + 10)) && !Cursor.cursorCircle {
			if Gravity.Circle < Gravity.Max && Circle.speedY < Physics.maxSpeed && Circle.circle.Y + Circle.radius > worldHeight - 1 {
				Gravity.Circle += Gravity.force
				Circle.speedY += Gravity.Circle * dT
			}else if Gravity.Circle > (Gravity.Max -1) && Rectangle.speedY < Physics.maxSpeed{
				Circle.speedY += Gravity.Circle * dT
			}
		}
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// camera setup ---------------------------------------------------------------------------------------------------------------------------------------------
		boxPos := rl.NewVector2(Rectangle.x + 150 ,Rectangle.y + 100)
		cameraOffset := rl.NewVector2(screenWidth/2, screenHeight/2)
		
		Cursor.Zoom = checkScroll(Cursor.Zoom)

		camera := rl.Camera2D{
			Target: boxPos,
			Offset: cameraOffset,
			Rotation: 0.0,
			Zoom: Cursor.Zoom,
		}
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// border vetor setup ---------------------------------------------------------------------------------------------------------------------------------------
		borderStart := rl.NewVector2(-10,-10)
		borderEnd := rl.NewVector2(worldWidth+30,worldHeight+30)
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------

		// move player according to speed ---------------------------------------------------------------------------------------------------------------------------
		Rectangle.x += Rectangle.speedX * dT
		Rectangle.y += Rectangle.speedY * dT
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// move stage circle according to speed ---------------------------------------------------------------------------------------------------------------------
		Circle.circle.X += Circle.speedX * dT
		Circle.circle.Y += Circle.speedY * dT
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------

		// player Texture -------------------------------------------------------------------------------------------------------------------------------------------
		textureSource := rl.NewRectangle(0, 0, float32(rectangleTexture.Width), float32(rectangleTexture.Height))
		player := rl.NewRectangle(Rectangle.x, Rectangle.y, 300, 200)
		origin := rl.NewVector2(0, 0)
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// collision check ------------------------------------------------------------------------------------------------------------------------------------------
		Rectangle.newSpeedX, Rectangle.newSpeedY, Circle.circle.X, Circle.circle.Y, Circle.newSpeedX, Circle.newSpeedY, Physics.didBounce =  HandleCollisionBetweenRecAndCircle(Circle.circle, Circle.radius, player, Rectangle.speedX, Rectangle.speedY, Circle.speedX, Circle.speedY)

		if Physics.didBounce {
			Rectangle.speedX = Rectangle.newSpeedX
			Rectangle.speedY = Rectangle.newSpeedY
			Circle.speedX = Circle.newSpeedX
			Circle.speedY = Circle.newSpeedY
			
			Rectangle.x = preX
			Rectangle.y = preY
		}
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
		
		// mouse interaction ------------------------------------------------------------------------------------------------------------------------------------
		Cursor.cursorAreaCircle, Cursor.cursorCircle = checkMouseLocationOverCircle(camera, Circle.circle, Circle.radius, &Circle.speedX, &Circle.speedY)
		Circle.circle = Cursor.cursorAreaCircle
		Rectangle.x, Rectangle.y, Cursor.cursorRec = checkMouseLocationOverRectangle(camera, player, &Rectangle.speedX, &Rectangle.speedY)
		player = rl.NewRectangle(Rectangle.x, Rectangle.y, 300, 200)
		Cursor.cursor = rl.GetMousePosition()

		if Cursor.cursorRec {
			Rectangle.speedX, Rectangle.speedY = 0.0, 0.0
		}else if Cursor.cursorCircle {
			Circle.speedX, Circle.speedY = 0.0, 0.0
		}
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------

		// render ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		rl.BeginDrawing() // start frame 
		
		// render objects here needed to be with the camera----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		rl.ClearBackground(rl.NewColor(R, G, B, 225))  // Draw Background

		Border= rl.NewRectangle(borderStart.X, borderStart.Y, borderEnd.X, borderEnd.Y)  // Bordor vectors setup
		
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------	
		

		rl.BeginMode2D(camera) // camera setup + start frame
		//render objects here to stay with the stage-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		
		for gridV := -padding; gridV <= worldWidth+padding; gridV += gridSpacing {  // Draw Vertical Grid
			lineStart := rl.NewVector2(gridV, -padding)
			lineEnd := rl.NewVector2(gridV, worldHeight+padding)
			rl.DrawLineEx(lineStart, lineEnd, 5.0, rl.NewColor(gR, gG, gB, 255))  // Draw Grid
		}
		for gridH := -padding; gridH <= worldWidth+padding; gridH += gridSpacing {  // Draw Horizontal Grid 
			lineStart := rl.NewVector2(-padding, gridH)
			lineEnd	:= rl.NewVector2(worldWidth+padding, gridH)
			rl.DrawLineEx(lineStart, lineEnd, 5.0, rl.NewColor(gR, gG, gB, 255))  // Draw Grid
		}

		rl.DrawRectangle(int32(preX), int32(preY), 300, 200, rl.GetColor(0x000044ff))  // Trail of Rectangle Shape 
		// rl.DrawRectangle(int32(x), int32(y), 300, 200, rl.ColorFromHSV(hueShift,0.0,0.0))  // Old script. no use to me but I'll keep it to always be able to see how it started
		
		rl.DrawTexturePro(rectangleTexture, textureSource, player, origin, 0.0, rl.White)  // Texture of Rectangle Shape
		
		rl.DrawText("Bouncy ractnagle", int32(Rectangle.x)+15, int32(Rectangle.y+80), 30, rl.ColorFromHSV(hueShift/2,-1.0,-1.0))  // Text on Rectangle Shape
		
		rl.DrawCircleV(Circle.circleTrail, Circle.radius, rl.GetColor(0x8b0000ff))  // trail of Circle shape
		rl.DrawCircleV(Circle.circle, Circle.radius, rl.Red)  // Circle Shape

		rl.DrawRectangleLinesEx(Border, 20.0, rl.NewColor(bR, bG, bB, 255))  // Border Box
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		
		rl.EndMode2D() // camera end frame

		// render objects here needed to be with the camera----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		rl.DrawText(fmt.Sprintf("Screen Width: %0.1f, Screen Height: %0.1f. halfScreenWidth: %0.1f, halfScreenHeight: %0.1f", screenWidth, screenHeight, float32(halfScreenWidth), float32(halfScreenHeight)), 10 , 40, 30, rl.GetColor(0x00FFFF77))  // Screen information Text
		rl.DrawText(fmt.Sprintln("Use arrow keys or W A S D to move the rectangle!"), 10, 90, 30, rl.GetColor(0x00FFFF77))  // Controls Text
		rl.DrawText(fmt.Sprintf("Speed X : %0.1f\nSpeed Y: %0.1f\nX: %0.1f\nY: %0.1f\nGravity: %0.1f\nZoom: %0.1f", Rectangle.speedX, Rectangle.speedY, Rectangle.x + 150, Rectangle.y + 100, Gravity.Rectangle, camera.Zoom), 10, 120, 30, rl.GetColor(0x00FFFF77))  // Extra information Text
		rl.DrawFPS(10, 10)  // Fps Text

		rl.DrawCircleV(Cursor.cursor, 20, rl.GetColor(0xffff0044))  // Cursor indicator
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
		rl.EndDrawing() // end frame
		//------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------


		// trailing movement setup ----------------------------------------------------------------------------------------------------------------------------------
		preX = Rectangle.x
		preY = Rectangle.y
		Circle.circleTrail = Circle.circle
		//-----------------------------------------------------------------------------------------------------------------------------------------------------------
	}	
}

