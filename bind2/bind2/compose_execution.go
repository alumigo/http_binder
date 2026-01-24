package bind2

import (
	"slices"
)

type ComposeExecution struct {
	preExecutions  []OptionExecutionEvent
	postExecutions []OptionExecutionEvent
}

//func (this *ComposeExecution[Type]) GetDefault() container.TypedGetter[Type] {
//
//	return this.preExecutions
//
//}

func (this *ComposeExecution) AddPreExecution(fn ...OptionExecutionEvent) {

	this.preExecutions = slices.Clip(append(this.preExecutions, fn...))
}

func (this *ComposeExecution) PreExecute(any any) error {

	for _, fn := range this.preExecutions {

		err := fn(any)
		if err != nil {
			return err
		}
	}

	return nil
}

func (this *ComposeExecution) AddPostExecution(fn ...OptionExecutionEvent) {

	this.preExecutions = slices.Clip(append(this.preExecutions, fn...))
}

func (this *ComposeExecution) PostExecute(any any) error {

	for _, fn := range this.postExecutions {

		err := fn(any)
		if err != nil {
			return err
		}
	}

	return nil
}
