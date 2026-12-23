package heapview

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/pprof/profile"
	"github.com/xmhrnx/giode/v2/devtools/memory"
)

type metadata struct {
	Heap, GoMemory uint64
	Resident       int64
	Variables      []memory.Variable
}

const prefix = "giode-memory-v1 "

type Site struct {
	Local          bool
	Function, File string
	Line           int
}
type Counts struct {
	Live, Objects, Alloc int64
}

type sample struct {
	Counts
	Stack   []Site
	largest int64
}

// Snapshot stores one entry per allocation line. Each sample is charged
// once, including inlined and recursive stacks.
type Snapshot struct {
	At time.Time
	metadata
	Counts
	sites map[Site]*sample
}

func Load(path string, src *Sources) (*Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := profile.Parse(f)
	if err != nil {
		return nil, fmt.Errorf("read heap profile: %w", err)
	}
	return summarize(p, src)
}

// Consume reads the private mailbox. Export a regular pprof file including
// the measurements as a profile comment, never a second sidecar file.
func Consume(data []byte, src *Sources, out string, pid int) (*Snapshot, error) {
	header, body, ok := bytes.Cut(data, []byte("\n"))
	var meta metadata
	if !ok || json.Unmarshal(header, &meta) != nil {
		return nil, errors.New("invalid memory snapshot")
	}
	if meta.Resident == 0 {
		meta.Resident = resident(pid)
	}
	header, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	p, err := profile.ParseData(body)
	if err != nil {
		return nil, err
	}
	p.Comments = append(p.Comments, prefix+string(header))
	s, err := summarize(p, src)
	if err == nil && out != "" {
		err = save(out, p.Write)
	}
	return s, err
}

func save(path string, write func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".giode-memory-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = errors.Join(write(f), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func summarize(p *profile.Profile, src *Sources) (*Snapshot, error) {
	index := func(kind, unit string) int {
		return slices.IndexFunc(p.SampleType, func(t *profile.ValueType) bool { return t.Type == kind && t.Unit == unit })
	}
	live, objects, alloc := index("inuse_space", "bytes"), index("inuse_objects", "count"), index("alloc_space", "bytes")
	if live < 0 {
		return nil, errors.New("expected a Go heap profile with inuse_space bytes")
	}
	s := &Snapshot{At: time.Unix(0, p.TimeNanos), sites: make(map[Site]*sample)}
	for _, c := range p.Comments {
		if raw, ok := strings.CutPrefix(c, prefix); ok {
			if err := json.Unmarshal([]byte(raw), &s.metadata); err != nil {
				return nil, err
			}
		}
	}
	for i, v := range s.Variables {
		if rel, ok := src.local(v.File); ok {
			s.Variables[i].File = rel
		}
	}
	slices.SortFunc(s.Variables, func(a, b memory.Variable) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Name, b.Name))
	})
	for _, v := range p.Sample {
		var stack []Site
		app := -1
		for _, loc := range v.Location {
			for _, line := range loc.Line {
				f := line.Function
				if f == nil {
					continue
				}
				frame := Site{Function: f.Name, File: f.Filename, Line: int(line.Line)}
				if rel, ok := src.local(f.Filename); ok {
					frame.File, frame.Local = rel, true
					if app < 0 {
						app = len(stack)
					}
				}
				stack = append(stack, frame)
			}
		}
		if len(stack) == 0 {
			stack = []Site{{Function: "(unsymbolized)"}}
		}
		// For library allocations show the closest app call. If there
		// isn't one (a worker goroutine, for example) keep the real leaf.
		key := stack[max(0, app)]
		entry := s.sites[key]
		if entry == nil {
			entry = &sample{}
			s.sites[key] = entry
		}
		if len(entry.Stack) == 0 || v.Value[live] > entry.largest {
			entry.Stack, entry.largest = stack, v.Value[live]
		}
		entry.Live += v.Value[live]
		s.Live += v.Value[live]
		if alloc >= 0 {
			entry.Alloc += v.Value[alloc]
			s.Alloc += v.Value[alloc]
		}
		if objects >= 0 {
			entry.Objects += v.Value[objects]
			s.Objects += v.Value[objects]
		}
	}
	return s, nil
}

type Row struct {
	Site
	Counts
	Growth int64
	Target string
	Stack  []Site
}

type Measurement struct {
	memory.Variable
	Growth int64
}

type Report struct {
	Order        string
	AppOnly      bool
	Measurements []Measurement
	*Snapshot
	Compared bool
	Growth   int64
	Rows     []Row
}

func Compare(s, base *Snapshot, src *Sources, order string, appOnly bool) Report {
	r := Report{Snapshot: s, Compared: base != nil, Order: order, AppOnly: appOnly}
	before := map[string]memory.Variable{}
	if base != nil {
		for _, v := range base.Variables {
			before[v.Name] = v
		}
	}
	for _, v := range s.Variables {
		m := Measurement{Variable: v}
		if base != nil {
			m.Growth = v.Bytes - before[v.Name].Bytes
		}
		r.Measurements = append(r.Measurements, m)
		delete(before, v.Name)
	}
	for _, v := range before {
		change := -v.Bytes
		v.Bytes = 0
		r.Measurements = append(r.Measurements, Measurement{v, change})
	}
	slices.SortFunc(r.Measurements, func(a, b Measurement) int {
		if order == "growth" && a.Growth != b.Growth {
			return cmp.Compare(b.Growth, a.Growth)
		}
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Name, b.Name))
	})
	rows := map[Site]Row{}
	if base != nil {
		r.Growth = s.Live - base.Live
		for site, b := range base.sites {
			if b.Live != 0 {
				rows[site] = Row{Site: site, Growth: -b.Live, Stack: b.Stack}
			}
		}
	}
	for site, cur := range s.sites {
		row := rows[site]
		row.Site, row.Counts, row.Stack = site, cur.Counts, cur.Stack
		if base != nil {
			row.Growth += cur.Live
		}
		rows[site] = row
	}
	value := func(row Row) int64 {
		switch order {
		case "growth":
			if r.Compared {
				return row.Growth
			}
		case "alloc":
			return row.Alloc
		}
		return row.Live
	}
	for _, row := range rows {
		if appOnly && !row.Local {
			continue
		}
		if row.Live == 0 && row.Growth == 0 && row.Alloc == 0 {
			continue
		}
		if row.Local {
			row.Target = src.target(row.File, row.Line)
		}
		r.Rows = append(r.Rows, row)
	}
	slices.SortFunc(r.Rows, func(a, b Row) int {
		return cmp.Or(cmp.Compare(value(b), value(a)), cmp.Compare(b.Live, a.Live), strings.Compare(a.Function, b.Function), strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return r
}
