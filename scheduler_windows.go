package main

import (
	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func automation(id string) *ole.IDispatch {
	obj, err := oleutil.CreateObject(id)
	if err != nil {
		return nil
	}
	defer obj.Release()
	d, err := obj.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil
	}
	return d
}

func propString(d *ole.IDispatch, key string) string {
	if d == nil {
		return ""
	}
	v, err := oleutil.GetProperty(d, key)
	if err != nil || v == nil {
		return ""
	}
	defer v.Clear()
	return v.ToString()
}

func (s *Scan) tasks() {
	api := automation("Schedule.Service")
	if api == nil {
		s.warn("tasks")
		return
	}
	defer api.Release()
	result, err := oleutil.CallMethod(api, "Connect")
	if err != nil {
		s.warn("tasks")
		return
	}
	if result != nil {
		result.Clear()
	}
	root, err := oleutil.CallMethod(api, "GetFolder", `\`)
	if err != nil || root == nil {
		s.warn("tasks")
		return
	}
	defer root.Clear()
	s.visitFolder(root.ToIDispatch(), 0)
}

func (s *Scan) collect(d *ole.IDispatch, method string, flag int32, fn func(*ole.IDispatch)) {
	v, err := oleutil.CallMethod(d, method, flag)
	if err != nil || v == nil {
		s.warn("tasks")
		return
	}
	defer v.Clear()
	list := v.ToIDispatch()
	if list == nil {
		s.warn("tasks")
		return
	}
	count, err := oleutil.GetProperty(list, "Count")
	if err != nil || count == nil {
		s.warn("tasks")
		return
	}
	defer count.Clear()
	for i := int32(1); i <= int32(count.Val); i++ {
		item, err := oleutil.GetProperty(list, "Item", i)
		if err != nil || item == nil {
			s.warn("tasks")
			continue
		}
		if obj := item.ToIDispatch(); obj != nil {
			fn(obj)
		}
		item.Clear()
	}
}

func (s *Scan) visitFolder(folder *ole.IDispatch, depth int) {
	if folder == nil || depth > 48 {
		s.warn("tasks")
		return
	}
	s.collect(folder, "GetTasks", 1, func(task *ole.IDispatch) {
		path := propString(task, "Path")
		name := propString(task, "Name")
		if name == "" || path == "" {
			s.warn("tasks")
			return
		}
		state := "unknown"
		if v, err := oleutil.GetProperty(task, "Enabled"); err == nil && v != nil {
			if b, ok := v.Value().(bool); ok {
				state = "disabled"
				if b {
					state = "enabled"
				}
			}
			v.Clear()
		}
		e := Entry{Kind: "tasks", Key: name, Name: name, Scope: "machine", Location: path, State: state}
		e.finish()
		s.Entries = append(s.Entries, e)
	})
	s.collect(folder, "GetFolders", 0, func(f *ole.IDispatch) { s.visitFolder(f, depth+1) })
}
