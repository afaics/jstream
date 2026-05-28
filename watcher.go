package jstream

import (
	"unicode/utf8"
)

// Watcher is a convenience feature designed to make using the "WatchKey" easier.
type Watcher struct {
	runeIdx int
	sendIdx int
	sendCB  func(string)
}

func (f *Watcher) Reset(cb func(string)) {
	f.runeIdx = 0
	f.sendIdx = 0
	f.sendCB = cb
}

// reset Watcher and returns Watcher.Watch
func (f *Watcher) WatchFunc(cb func(string)) func([]byte, bool) {
	f.Reset(cb)
	return f.Watch
}

func (f *Watcher) Watch(buf []byte, end bool) {
	valid := utf8.FullRune(buf[f.runeIdx:])
	if valid || end {
		//log.Printf("watch=%v ,len:%v, end:%v\n", string(buf), len(string(buf)), end)
		f.runeIdx = len(buf)
		if f.runeIdx > 0 {
			ch := buf[f.runeIdx-1]
			if ch == ' ' || ch == '\n' || ch == '\t' || end {
				stringCnt := f.runeIdx - f.sendIdx
				//words := len(strings.Fields(string(buf[sendIdx:runeIdx])))
				if stringCnt > 31 || (end && stringCnt > 0) {
					if f.sendCB != nil {
						f.sendCB(string(buf[f.sendIdx:f.runeIdx]))
					}
					f.sendIdx = f.runeIdx
				}
			}
		}
		if end {
			if f.sendCB != nil {
				f.sendCB("")
			}
		}
	}
}
