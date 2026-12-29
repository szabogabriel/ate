package cli

import (
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func printReconcilePlan(w io.Writer, plan *storage.ReconcilePlan) {
	if plan == nil {
		return
	}
	for _, item := range plan.Items {
		fmt.Fprintf(w, "%s %s\n", item.Action, item.Path)
	}
	for _, ambiguity := range plan.Ambiguities {
		fmt.Fprintf(w, "warning: %s\n", ambiguity)
	}
}
