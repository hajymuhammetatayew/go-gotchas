package solution

import "io"

// ProcessAll opens each named resource, passes it to handle, and closes it
// before moving to the next resource.
func ProcessAll(names []string, open func(name string) (io.Closer, error), handle func(io.Closer) error) error {
	for _, name := range names {
		if err := processOne(name, open, handle); err != nil {
			return err
		}
	}
	return nil
}

func processOne(name string, open func(name string) (io.Closer, error), handle func(io.Closer) error) error {
	r, err := open(name)
	if err != nil {
		return err
	}
	defer r.Close()

	return handle(r)
}
