package exercise

import "io"

// ProcessAll opens each named resource, passes it to handle, and closes it.
//
// BUG: defer r.Close() is inside the loop, so every resource stays open until
// ProcessAll returns.
//
// TODO: Fix ProcessAll so each resource is closed before the next iteration begins.
func ProcessAll(names []string, open func(name string) (io.Closer, error), handle func(io.Closer) error) error {
	for _, name := range names {
		r, err := open(name)
		if err != nil {
			return err
		}
		defer r.Close()

		if err := handle(r); err != nil {
			return err
		}
	}
	return nil
}
