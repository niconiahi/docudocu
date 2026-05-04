// Package hunspell provides CGO bindings to the Hunspell spell checking library.
// Hunspell is the spell checker used by LibreOffice, Mozilla Firefox, Google Chrome, and many others.
//
// This package requires libhunspell to be installed:
//   - macOS: brew install hunspell
//   - Ubuntu/Debian: apt-get install libhunspell-dev
//   - Fedora: dnf install hunspell-devel
package hunspell

/*
#cgo pkg-config: hunspell
#include <stdlib.h>
#include <hunspell.h>
*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"
)

// Hunspell wraps the Hunspell C library handle.
type Hunspell struct {
	handle *C.Hunhandle
	mutex  sync.Mutex
}

// ERROR_DICTIONARY_NOT_FOUND is returned when dictionary files cannot be loaded.
var ERROR_DICTIONARY_NOT_FOUND = errors.New("hunspell: dictionary files not found")

// ERROR_NULL_HANDLE is returned when the Hunspell handle is nil.
var ERROR_NULL_HANDLE = errors.New("hunspell: null handle")

// New creates a new Hunspell instance from affix and dictionary files.
// The affpath is the path to the .aff file, dpath is the path to the .dic file.
//
// Example paths:
//   - macOS (Homebrew): /opt/homebrew/share/hunspell/en_US.aff, en_US.dic
//   - Linux: /usr/share/hunspell/en_US.aff, en_US.dic
func New(affpath, dpath string) (*Hunspell, error) {
	c_affpath := C.CString(affpath)
	c_dpath := C.CString(dpath)
	defer C.free(unsafe.Pointer(c_affpath))
	defer C.free(unsafe.Pointer(c_dpath))

	handle := C.Hunspell_create(c_affpath, c_dpath)
	if handle == nil {
		return nil, ERROR_DICTIONARY_NOT_FOUND
	}

	return &Hunspell{handle: handle}, nil
}

// Close destroys the Hunspell instance and frees memory.
func (hunspell *Hunspell) Close() {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle != nil {
		C.Hunspell_destroy(hunspell.handle)
		hunspell.handle = nil
	}
}

// Spell checks if a word is correctly spelled.
// Returns true if the word is valid, false otherwise.
func (hunspell *Hunspell) Spell(word string) bool {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle == nil {
		return false
	}

	c_word := C.CString(word)
	defer C.free(unsafe.Pointer(c_word))

	result := C.Hunspell_spell(hunspell.handle, c_word)
	return result != 0
}

// Suggest returns spelling suggestions for a misspelled word.
func (hunspell *Hunspell) Suggest(word string) []string {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle == nil {
		return nil
	}

	c_word := C.CString(word)
	defer C.free(unsafe.Pointer(c_word))

	var slst **C.char
	count := C.Hunspell_suggest(hunspell.handle, &slst, c_word)

	if count == 0 || slst == nil {
		return nil
	}

	result := c_string_list_to_go(slst, int(count))
	C.Hunspell_free_list(hunspell.handle, &slst, count)

	return result
}

// Stem returns the stem(s) of a word.
// For example: "running" -> ["run"]
func (hunspell *Hunspell) Stem(word string) []string {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle == nil {
		return nil
	}

	c_word := C.CString(word)
	defer C.free(unsafe.Pointer(c_word))

	var slst **C.char
	count := C.Hunspell_stem(hunspell.handle, &slst, c_word)

	if count == 0 || slst == nil {
		return nil
	}

	result := c_string_list_to_go(slst, int(count))
	C.Hunspell_free_list(hunspell.handle, &slst, count)

	return result
}

// Analyze returns morphological analysis of a word.
// Returns flags and attributes describing the word's grammatical properties.
func (hunspell *Hunspell) Analyze(word string) []string {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle == nil {
		return nil
	}

	c_word := C.CString(word)
	defer C.free(unsafe.Pointer(c_word))

	var slst **C.char
	count := C.Hunspell_analyze(hunspell.handle, &slst, c_word)

	if count == 0 || slst == nil {
		return nil
	}

	result := c_string_list_to_go(slst, int(count))
	C.Hunspell_free_list(hunspell.handle, &slst, count)

	return result
}

// Generate generates word forms from a word based on another word's morphology.
// For example: Generate("example", "examples") might return plural forms.
//
// word: the word to generate forms for
// word2: a word whose morphology should be applied
func (hunspell *Hunspell) Generate(word string, word2 string) []string {
	hunspell.mutex.Lock()
	defer hunspell.mutex.Unlock()

	if hunspell.handle == nil {
		return nil
	}

	c_word := C.CString(word)
	c_word2 := C.CString(word2)
	defer C.free(unsafe.Pointer(c_word))
	defer C.free(unsafe.Pointer(c_word2))

	var slst **C.char
	count := C.Hunspell_generate(hunspell.handle, &slst, c_word, c_word2)

	if count == 0 || slst == nil {
		return nil
	}

	result := c_string_list_to_go(slst, int(count))
	C.Hunspell_free_list(hunspell.handle, &slst, count)

	return result
}

// c_string_list_to_go converts a C string array to a Go string slice.
func c_string_list_to_go(slst **C.char, count int) []string {
	if count <= 0 || slst == nil {
		return nil
	}

	// Convert C array to Go slice
	slice := unsafe.Slice(slst, count)
	result := make([]string, count)

	for i := 0; i < count; i++ {
		result[i] = C.GoString(slice[i])
	}

	return result
}
