package main

import (
	"math"
	"net/http"
	"slices"
	"sort"
)

// The persisted coordinates use the original ten-column units. Quarter steps
// are exact in binary and keep integer layouts at their original positions.
const gridColumns = 10
const subdivisions = 4
const maxGridRow = 2048
const maxTileRows = 12

type LayoutEdit struct {
	Action string             `json:"action"`
	ID     string             `json:"id"`
	Target string             `json:"target,omitempty"`
	X      float64            `json:"x"`
	Y      float64            `json:"y"`
	Width  float64            `json:"width"`
	Height float64            `json:"height"`
	Rows   map[string]float64 `json:"rows,omitempty"`
}

func editLayout(cfg *Config, edit LayoutEdit) error {
	if serviceIndex(cfg, edit.ID) < 0 {
		return problem{http.StatusNotFound, "Service not found"}
	}

	grid := cfg.Layout.Grid
	index := tileIndex(grid, edit.ID)
	switch edit.Action {
	case "pin":
		if index >= 0 {
			return nil
		}
		tile := Tile{ID: edit.ID, W: 5, H: 2}
		for tile.Y <= maxGridRow {
			if !occupied(grid, tile) {
				cfg.Layout.Grid = append(grid, tile)
				return nil
			}
			tile.X += tile.W
			if tile.X >= gridColumns {
				tile.X = 0
				tile.Y += tile.H
			}
		}
		return problem{http.StatusConflict, "The grid is full"}
	case "unpin":
		if index >= 0 {
			cfg.Layout.Grid = slices.Delete(grid, index, index+1)
		}
		return nil
	}
	if index < 0 {
		return problem{http.StatusConflict, "Pin the service before arranging it"}
	}
	switch edit.Action {
	case "earlier", "later", "swap":
		sort.SliceStable(grid, func(i, j int) bool {
			if grid[i].Y == grid[j].Y {
				return grid[i].X < grid[j].X
			}
			return grid[i].Y < grid[j].Y
		})
		index = tileIndex(grid, edit.ID)
		next := index - 1
		if edit.Action == "later" {
			next = index + 1
		}
		if edit.Action == "swap" {
			next = tileIndex(grid, edit.Target)
		}
		if next < 0 || next >= len(grid) {
			return problem{http.StatusConflict, "The destination tile is unavailable"}
		}
		// Exchange slots so differently sized tiles never displace a third tile.
		grid[index].ID, grid[next].ID = grid[next].ID, grid[index].ID
	case "move", "place":
		tile := grid[index]
		tile.X, tile.Y = edit.X, edit.Y
		if edit.Action == "place" {
			tile.W, tile.H = edit.Width, edit.Height
		}
		if !tile.fitsGrid() {
			return problem{http.StatusBadRequest, "Choose a size and position within the grid"}
		}
		if len(edit.Rows) > 0 {
			if edit.Action != "place" || tile.X != grid[index].X || tile.Y != grid[index].Y {
				return problem{http.StatusBadRequest, "Only resizing can shift other tiles"}
			}
			// Check the entire proposed layout before committing any of it.
			proposed := slices.Clone(grid)
			proposed[index] = tile
			changed := 0
			for i, other := range grid {
				if row, ok := edit.Rows[other.ID]; ok {
					if i == index || row < other.Y || row > maxGridRow || !onGrid(row) {
						return problem{http.StatusBadRequest, "Invalid tile position"}
					}
					proposed[i].Y = row
					changed++
				}
			}
			if changed != len(edit.Rows) {
				return problem{http.StatusConflict, "The grid has changed"}
			}
			for _, placed := range proposed {
				if _, moved := edit.Rows[placed.ID]; (moved || placed.ID == tile.ID) && occupied(proposed, placed) {
					return problem{http.StatusConflict, "Tiles would overlap"}
				}
			}
			cfg.Layout.Grid = proposed
			return nil
		}
		if occupied(grid, tile) {
			return problem{http.StatusConflict, "That space already contains another tile"}
		}
		grid[index] = tile
	default:
		return problem{http.StatusBadRequest, "Choose a valid layout action"}
	}
	return nil
}

func occupied(grid []Tile, tile Tile) bool {
	return slices.ContainsFunc(grid, func(other Tile) bool {
		return tile.ID != other.ID && tile.X < other.X+other.W && other.X < tile.X+tile.W &&
			tile.Y < other.Y+other.H && other.Y < tile.Y+tile.H
	})
}

func tileIndex(grid []Tile, id string) int {
	return slices.IndexFunc(grid, func(tile Tile) bool { return tile.ID == id })
}

func serviceIndex(cfg *Config, id string) int {
	return slices.IndexFunc(cfg.Services, func(service Service) bool { return service.ID == id })
}

func onGrid(n float64) bool {
	return math.Trunc(n*subdivisions) == n*subdivisions
}

func (tile Tile) fitsGrid() bool {
	return onGrid(tile.X) && onGrid(tile.Y) && onGrid(tile.W) && onGrid(tile.H) &&
		tile.X >= 0 && tile.X < gridColumns && tile.Y >= 0 && tile.Y <= maxGridRow &&
		tile.W >= 0.75 && tile.W <= gridColumns-tile.X && tile.H >= 1 && tile.H <= maxTileRows
}

func (app *App) saveGrid(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("If-Match") == "" {
		writeError(w, problem{http.StatusPreconditionRequired, "Reload the layout before saving"})
		return
	}
	var input struct {
		Grid []Tile `json:"grid"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	app.update(w, r, func(cfg *Config) error {
		return applyGrid(cfg, input.Grid)
	})
}

// A layout save can change geometry only. Pinning stays with service management.
func applyGrid(cfg *Config, grid []Tile) error {
	if grid == nil || len(grid) != len(cfg.Layout.Grid) {
		return problem{http.StatusBadRequest, "Include all pinned tiles"}
	}
	remaining := make(map[string]bool, len(grid))
	for _, tile := range cfg.Layout.Grid {
		remaining[tile.ID] = true
	}
	occupiedRows := make(map[int]uint64)
	for _, tile := range grid {
		if !remaining[tile.ID] {
			return problem{http.StatusBadRequest, "Each pinned service must appear exactly once"}
		}
		delete(remaining, tile.ID)
		if !tile.fitsGrid() {
			return problem{http.StatusBadRequest, "Choose a size and position within the grid"}
		}
		width := int(tile.W * subdivisions)
		columns := (uint64(1)<<width - 1) << int(tile.X*subdivisions)
		for row := int(tile.Y * subdivisions); row < int((tile.Y+tile.H)*subdivisions); row++ {
			if occupiedRows[row]&columns != 0 {
				return problem{http.StatusConflict, "Tiles would overlap"}
			}
			occupiedRows[row] |= columns
		}
	}
	cfg.Layout.Grid = grid
	return nil
}
