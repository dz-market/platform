package config

import "reflect"

func (r *References) discover(v reflect.Value) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}

		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		if ref, ok := asReference(v); ok {
			if ref.initialized() {
				r.refs = append(r.refs, ref)
			}

			return
		}

		for i := range v.NumField() {
			field := v.Type().Field(i)

			if fieldName(field) == "" {
				continue
			}

			r.discover(v.Field(i))
		}

	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			r.discover(v.Index(i))
		}

	case reflect.Map:
		iter := v.MapRange()

		for iter.Next() {
			r.discover(iter.Value())
		}
	}
}

func asReference(v reflect.Value) (deferredReference, bool) {
	if v.CanAddr() {
		ref, ok := v.Addr().Interface().(deferredReference)

		return ref, ok
	}

	if !reflect.PointerTo(v.Type()).Implements(reflect.TypeFor[deferredReference]()) {
		return nil, false
	}

	ptr := reflect.New(v.Type())
	ptr.Elem().Set(v)

	ref, ok := ptr.Interface().(deferredReference)

	return ref, ok
}
