package search_service

import (
	"context"
	"errors"
	"strings"

	"secha-fond/internal/app/domain/company"
)

func (svc *Service) loadRow(ctx context.Context, item company.Company) (company.Row, error) {
	row := company.Row{
		Company:     item,
		GirboSource: item.Source,
	}

	fin, err := svc.provider.Financials(ctx, item.ID)
	if errors.Is(err, company.ErrAccessBlocked) {
		return row, err
	}
	row.Fin = fin
	row.FinErr = err

	row.ECG, row.ECGSource, row.ECGErr = svc.loadECG(ctx, item.INN)
	row.PublicCapital, row.PublicCapitalErr = svc.loadPublicCapital(ctx, item.INN)
	row.PublicCapitalSource = row.PublicCapital.Source

	return row, nil
}

func (svc *Service) loadECG(ctx context.Context, inn string) (*company.ECG, company.Source, error) {
	key := strings.TrimSpace(inn)
	if svc.ecgProvider == nil {
		return nil, company.Source{}, company.ErrECGNotFound
	}

	ecg, err := svc.ecgProvider.Rating(ctx, key)
	if err != nil {
		return nil, ecg.Source, err
	}

	return &ecg, ecg.Source, nil
}

func (svc *Service) loadPublicCapital(ctx context.Context, inn string) (company.PublicCapital, error) {
	key := strings.TrimSpace(inn)
	if key == "" {
		return company.PublicCapital{}, errors.New("пустой ИНН")
	}
	if svc.publicCapitalProvider == nil {
		return company.PublicCapital{}, errors.New("провайдер реестра общественного капитала не настроен")
	}

	return svc.publicCapitalProvider.Lookup(ctx, key)
}
