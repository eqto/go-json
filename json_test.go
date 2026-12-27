package json_test

import (
	"reflect"
	"testing"

	"github.com/eqto/go-json"
)

func TestSetParsedArray(t *testing.T) {
	parsed := json.ParseString(`[{"id":1},{"id":2}]`)
	if !parsed.IsValid() {
		t.Fatal(parsed.Error())
	}
	users := parsed.Array()
	if len(users) != 2 {
		t.Fatalf("parsed %d users, want 2", len(users))
	}
	obj := json.Object{}
	obj.Set("users", users)

	if got := obj.GetArray("users"); !reflect.DeepEqual(got, []interface{}{users[0], users[1]}) {
		t.Errorf("GetArray returned %v, want %v", got, users)
	}
	if got := obj.GetObjectArray("users"); !reflect.DeepEqual(got, users) {
		t.Errorf("GetObjectArray returned %v, want %v", got, users)
	}
}

func TestGetObjectArraySkipsNulls(t *testing.T) {
	users := json.ParseString(`[null,{"id":1}]`).Array()
	obj := json.Object{"users": users}
	want := []json.Object{{"id": float64(1)}}
	if got := obj.GetObjectArray("users"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGetObjectArrayMixed(t *testing.T) {
	obj := json.Object{"users": []interface{}{
		json.Object{"id": 1}, nil, "skip", map[string]interface{}(nil), map[string]interface{}{"id": 2},
	}}
	want := []json.Object{{"id": 1}, {"id": 2}}
	if got := obj.GetObjectArray("users"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGetArrayTypedValues(t *testing.T) {
	obj := json.Object{
		"tags":  []string{"go", "json"},
		"users": []map[string]interface{}{{"id": 1}},
		"ids":   [2]int{1, 2},
	}
	if got := obj.GetArray("tags"); !reflect.DeepEqual(got, []interface{}{"go", "json"}) {
		t.Errorf("unexpected tags %v", got)
	}
	if got := obj.GetObjectArray("users"); !reflect.DeepEqual(got, []json.Object{{"id": 1}}) {
		t.Errorf("unexpected users %v", got)
	}
	if got := obj.GetArray("ids"); !reflect.DeepEqual(got, []interface{}{1, 2}) {
		t.Errorf("unexpected ids %v", got)
	}
}

func TestGetIntArrayTypedValues(t *testing.T) {
	want := []int{95, 88, 76}
	for _, scores := range []interface{}{[]float64{95.5, 88, 76.5}, []int64{95, 88, 76}, want} {
		obj := json.Object{}
		obj.Set("scores", scores)
		if got := obj.GetIntArray("scores"); !reflect.DeepEqual(got, want) {
			t.Errorf("GetIntArray for %T returned %v, want %v", scores, got, want)
		}
	}
}

func TestParsedArrayFiltering(t *testing.T) {
	obj := json.ParseString(`{"items":[1.5,null,{"id":2},"3",true]}`).Object()
	if got := obj.GetIntArray("items"); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("unexpected numbers %v", got)
	}
	if got := obj.GetObjectArray("items"); !reflect.DeepEqual(got, []json.Object{{"id": float64(2)}}) {
		t.Errorf("unexpected objects %v", got)
	}
}

func TestGetArrayFallback(t *testing.T) {
	obj := json.Object{"null": nil, "scalar": "text", "bytes": []byte("abc"), "empty": []int(nil)}
	for _, key := range []string{"missing", "null", "scalar", "bytes", "empty"} {
		if got := obj.GetArray(key); got == nil || len(got) != 0 {
			t.Errorf("GetArray(%q) = %#v, want an empty slice", key, got)
		}
	}
}
