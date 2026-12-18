package main

import "runtime"

// Cocoa requires GLFW to run on the process's initial thread. Pin main
// during package initialization, before the scheduler can move it.
func init() { runtime.LockOSThread() }
