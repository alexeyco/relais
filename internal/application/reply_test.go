package application_test

import (
	"errors"
	"testing"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/application/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

var errPublishFailed = errors.New("publish failed")

func TestSubmitReply(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	writer := mocks.NewMockReplyWriter(ctrl)
	submit := application.NewSubmitReply(writer)
	ctx := t.Context()
	input := application.ReplyInput{
		Address: "/tmp/response.json",
		Reply:   domain.Reply{Kind: domain.Rewrite},
	}

	writer.EXPECT().Publish(ctx, input.Address, input.Reply).Return(nil)

	err := submit.Submit(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	failure := errPublishFailed
	writer.EXPECT().Publish(ctx, input.Address, input.Reply).Return(failure)

	err = submit.Submit(ctx, input)
	if !errors.Is(err, failure) {
		t.Fatalf("Submit() = %v, want %v", err, failure)
	}
}

func TestSubmitReplyRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	submit := application.NewSubmitReply(mocks.NewMockReplyWriter(ctrl))

	for _, input := range []application.ReplyInput{
		{Reply: domain.Reply{Kind: domain.Rewrite}},
		{Address: "/tmp/response.json", Reply: domain.Reply{Kind: domain.Text}},
		{Address: "/tmp/response.json", Reply: domain.Reply{Kind: "unknown"}},
	} {
		err := submit.Submit(t.Context(), input)
		if err == nil {
			t.Fatalf("invalid input accepted: %+v", input)
		}
	}
}
