package httpclient

import (
	"context"

	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/httpclient/apiclient"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/ports"
)

// EntitlementsService is ports.EntitlementsService over HTTP: the plan,
// limits and features of the workspace the server puts the request in.
type EntitlementsService struct {
	api *apiclient.ClientWithResponses
}

var _ ports.EntitlementsService = (*EntitlementsService)(nil)

// NewEntitlementsService returns a client for the server at baseURL, e.g.
// "http://localhost:8080".
func NewEntitlementsService(baseURL string, opts ...apiclient.ClientOption) (*EntitlementsService, error) {
	api, err := newAPI(baseURL, opts...)
	if err != nil {
		return nil, err
	}
	return &EntitlementsService{api: api}, nil
}

func (s *EntitlementsService) CurrentEntitlements(ctx context.Context) (domain.Entitlements, error) {
	res, err := s.api.GetEntitlementsWithResponse(ctx)
	if err != nil {
		return domain.Entitlements{}, err
	}
	if res.JSON200 == nil {
		return domain.Entitlements{}, toError(res.StatusCode(), res.ApplicationproblemJSONDefault)
	}
	return toEntitlements(*res.JSON200), nil
}

func toEntitlements(entitlements apiclient.Entitlements) domain.Entitlements {
	limits := make(map[string]domain.Limit, len(entitlements.Limits))
	for name, limit := range entitlements.Limits {
		limits[name] = domain.Limit{Name: name, Max: limit.Max, WhenOver: domain.OverLimitBehavior(limit.WhenOver)}
	}
	features := make(map[string]domain.Feature, len(entitlements.Features))
	for key, feature := range entitlements.Features {
		features[key] = toFeature(key, feature)
	}
	return domain.Entitlements{Plan: entitlements.Plan, Limits: limits, Features: features}
}

// toFeature reads a feature back as the core built it.
func toFeature(key string, feature apiclient.Feature) domain.Feature {
	return domain.Feature{Key: key, Name: feature.Name, IsOn: feature.IsOn, WhenOff: domain.FeatureOffBehavior(feature.WhenOff), AvailableOn: fromAvailableOn(feature.AvailableOn)}
}

// fromAvailableOn reads an upgrade hint back as the core built it: the API
// always sends availableOn as a list, and an empty one (no hint) becomes nil
// again.
func fromAvailableOn(plans []string) []string {
	if len(plans) == 0 {
		return nil
	}
	return plans
}
