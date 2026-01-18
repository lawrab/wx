package animation

// View is implemented on the Model struct in model.go.
// This file exists for organizational clarity but delegates all rendering
// to the scene interface.

// The View() method on Model handles the case when scene is nil by returning
// an empty string, and otherwise delegates to scene.Render(width, height).
