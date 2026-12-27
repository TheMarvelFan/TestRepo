package prism

import "math"

type Position struct {
	x     float64
	y     float64
	angle float64
}

type Prism struct {
	id    int
	x     float64
	y     float64
	angle float64
}

func FindSequence(start Position, prisms []Prism) []int {
	if prisms == nil || len(prisms) == 0 {
        return []int{}
    }

	ret := []int{}
	var closestPrismId int
	var closestPrismDist float64
	var hitPrism Prism
	
	currPos := Position {
		x: start.x,
		y: start.y,
		angle: start.angle,
	}

	for {
		closestPrismDist = math.MaxFloat64
		closestPrismId = -1
		
		for i := 0; i < len(prisms); i++ {
			dist, onPath := prismOnPath(prisms[i], currPos)
			if onPath && closestPrismDist > dist {
				closestPrismDist = dist
				closestPrismId = i
			}
		}

		if closestPrismId == -1 {
			return ret
		}

		hitPrism = prisms[closestPrismId]
		currPos.angle += hitPrism.angle
		currPos.x = hitPrism.x
		currPos.y = hitPrism.y
		ret = append(ret, hitPrism.id)
	}
}

func prismOnPath(prism Prism, currPos Position) (float64, bool) {
    rad := currPos.angle * math.Pi / 180
	dx, dy := prism.x - currPos.x, prism.y - currPos.y

	forward := dx*math.Cos(rad) + dy*math.Sin(rad)
	offLine := -dx*math.Sin(rad) + dy*math.Cos(rad)

	return forward, forward > 0.01 && math.Abs(offLine) < 0.01
}
