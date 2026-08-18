package main

import "github.com/charmbracelet/lipgloss"

// Layout
const (
	minGridW = 20  // preview grid floor in characters
	minGridH = 6   // preview grid floor in characters
	resizeSm = "1" // hjkl step
	resizeLg = "5" // HJKL step
)

// Colors
var (
	colorTitle        = lipgloss.Color("#e78a4e")
	colorHelp         = lipgloss.Color("#665c54")
	colorStatusErr    = lipgloss.Color("#ea6962")
	colorBorder       = lipgloss.Color("#3d3d3d")
	colorPaneActive   = lipgloss.Color("#a9b665")
	colorPaneInactive = lipgloss.Color("#a89984")
	colorGhost        = lipgloss.Color("#e78a4e")
	colorText         = lipgloss.Color("#d4be98")
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorTitle)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorHelp)

	statusErrStyle = lipgloss.NewStyle().
			Foreground(colorStatusErr)

	layoutBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorder).
				Padding(0, 1)

	listStyle = lipgloss.NewStyle().
			Foreground(colorPaneInactive)

	listActiveStyle = lipgloss.NewStyle().
			Foreground(colorPaneActive)

	placementStyle = lipgloss.NewStyle().
			Foreground(colorGhost)

	inputStyle = lipgloss.NewStyle().
			Foreground(colorText)

	keyStyle = lipgloss.NewStyle().
			Foreground(colorText)

	dimStyle = lipgloss.NewStyle().
			Foreground(colorHelp)
)
