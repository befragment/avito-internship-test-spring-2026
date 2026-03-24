package fetch

// import "context"

type FetchAvailiableSlotsUsecase struct {
	slotrepo slotsRepository
}

func NewFetchAvailiableSlotsUsecase(sr slotsRepository) *FetchAvailiableSlotsUsecase {
	return &FetchAvailiableSlotsUsecase{
		slotrepo: sr,
	}
}

// func (uc *FetchAvailiableSlotsUsecase) Fetch(ctx context.Context, in )
