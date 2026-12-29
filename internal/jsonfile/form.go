package jsonfile

import "fmt"

// Form says which forms of a file this booster knows; the file has its number as
// "version". A booster reads the newest form that it knows and each older one, so
// an update always starts from the files of the version before.
//
// It writes only a form that the version before reads too, so the way back finds
// files that it can read: a new form comes first with Reads alone, and Writes
// follows in the next release.
type Form struct {
	Reads  int // the newest one
	Writes int
}

// CanRead says whether this booster can read the file at path into v, whose field
// at form has the file's number. No file is no fault.
func (f Form) CanRead(path string, v any, form *int) error {
	*form = f.Writes
	if _, err := Read(path, v); err != nil && *form <= f.Reads {
		return err
	}
	return f.Check(path, *form)
}

// Check says whether this booster can read the file at path, which has that form.
func (f Form) Check(path string, form int) error {
	if form >= 1 && form <= f.Reads {
		return nil
	}
	return fmt.Errorf("%s: version %d, this booster reads version %d", path, form, f.Reads)
}
