package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var shouldDragRec bool
var shouldDragCircle bool
var lastDragDeltaRec rl.Vector2
var lastDragDeltaCircle rl.Vector2

func checkMouseLocationOverCircle(camera2D rl.Camera2D,circlePos rl.Vector2, radius float32, speedX, speedY *float32) (rl.Vector2, bool) {
	cursor := rl.GetMousePosition()
	cursorMap := rl.GetScreenToWorld2D(cursor, camera2D)
	cursorDelta := rl.GetMouseDelta()

	if rl.IsMouseButtonDown(rl.MouseLeftButton) && rl.CheckCollisionPointCircle(cursorMap, circlePos, radius) && !shouldDragRec {
		shouldDragCircle = true
	}else if rl.IsMouseButtonReleased(rl.MouseLeftButton) && shouldDragCircle {
		shouldDragCircle = false
		cursorDeltaMap := rl.Vector2Scale(cursorDelta, 1.0/camera2D.Zoom)
		*speedX += lastDragDeltaCircle.X + cursorDeltaMap.X * 1.7
		*speedY += lastDragDeltaCircle.Y + cursorDeltaMap.Y * 1.7
	}

	if shouldDragCircle {
		cursorDeltaMap := rl.Vector2Scale(cursorDelta, 1.0/camera2D.Zoom)
		lastDragDeltaCircle = cursorDeltaMap
		
		circlePos.X = cursorMap.X
		circlePos.Y = cursorMap.Y

		if cursor.X > float32(rl.GetScreenWidth()) - 20.0 {
			circlePos.X += 20.0
		}else if cursor.X < 20.0 {
			circlePos.X -= 20.0
		}
		if cursor.Y > float32(rl.GetScreenHeight()) - 20.0 {
			circlePos.Y += 20.0
		}else if cursor.Y < 20.0 {
			circlePos.Y -= 20.0
		}

		return circlePos, true

	}
	return circlePos, false
}

func checkMouseLocationOverRectangle(camera2D rl.Camera2D, recPos rl.Rectangle, speedRecX , speedRecY *float32) (float32, float32, bool) {
	cursor := rl.GetMousePosition()
	cursorMap := rl.GetScreenToWorld2D(cursor, camera2D)
	cursorDelta := rl.GetMouseDelta()

	if rl.IsMouseButtonDown(rl.MouseLeftButton) && rl.CheckCollisionPointRec(cursorMap, recPos) && !shouldDragCircle {
		shouldDragRec = true
	}else if rl.IsMouseButtonReleased(rl.MouseLeftButton) && shouldDragRec{
		shouldDragRec = false
		cursorDeltaMap := rl.Vector2Scale(cursorDelta, 1.0/camera2D.Zoom)
		*speedRecX += lastDragDeltaRec.X + cursorDeltaMap.X * 2
		*speedRecY += lastDragDeltaRec.Y + cursorDeltaMap.Y * 2
	}

	if shouldDragRec {
		cursorDeltaMap := rl.Vector2Scale(cursorDelta, 1.0/camera2D.Zoom)
		lastDragDeltaRec = cursorDeltaMap
		
		recPos.X += cursorDeltaMap.X 
		recPos.Y += cursorDeltaMap.Y 

		if cursor.X > float32(rl.GetScreenWidth()) - 20.0 {
			recPos.X += 20.0
		}else if cursor.X < 20.0 {
			recPos.X -= 20.0
		}
		if cursor.Y > float32(rl.GetScreenHeight()) - 20.0 {
			recPos.Y += 20.0
		}else if cursor.Y < 20.0 {
			recPos.Y -= 20.0
		}

		return recPos.X, recPos.Y, true
		
	}

	return recPos.X, recPos.Y, false
}

func checkScroll(zoom float32) (float32) {
	scroll := rl.GetMouseWheelMoveV()

	if scroll.Y > 0 {
		zoom += 0.1
	}else if scroll.Y < 0 {
		zoom -= 0.1
	}

	if zoom >= 3.0 {
		zoom = 3.0
	}else if zoom < 0.1 {
		zoom = 0.1
	}

	return zoom
}