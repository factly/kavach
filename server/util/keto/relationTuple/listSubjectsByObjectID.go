package keto

import (
	"errors"
	"net/url"
)

// ListSubjectsByObjectID returns the subject ids that hold a relation on an object, such as the members of an
// organisation. It reads every page of /relation-tuples: Keto answers 100 tuples a page, and stopping at the first
// left out every member past the hundredth.
func ListSubjectsByObjectID(namespace, relation, object_id string) ([]string, error) {
	if object_id == "" {
		return nil, errors.New("object_id is a required field")
	}
	params := url.Values{}
	if namespace != "" {
		params.Add("namespace", namespace)
	}
	if relation != "" {
		params.Add("relation", relation)
	}
	params.Add("object", object_id)

	tuples, err := listRelationTuples(params)
	if err != nil {
		return nil, err
	}
	subjectList := make([]string, 0, len(tuples))
	for _, tuple := range tuples {
		// A tuple whose subject is a subject set has no subject_id.
		if tuple.SubjectID != "" {
			subjectList = append(subjectList, tuple.SubjectID)
		}
	}
	return subjectList, nil
}
