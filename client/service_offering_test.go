package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/cloudfoundry/go-cfclient/v3/client"
	"github.com/cloudfoundry/go-cfclient/v3/resource"
	"github.com/cloudfoundry/go-cfclient/v3/testutil"
)

func TestServiceOfferings(t *testing.T) {
	g := testutil.NewObjectJSONGenerator()
	so := g.ServiceOffering().JSON
	so2 := g.ServiceOffering().JSON

	tests := []RouteTest{
		{
			Description: "Delete service offering",
			Route: testutil.MockRoute{
				Method:   "DELETE",
				Endpoint: "/v3/service_offerings/928a32d9-8101-4b86-85a4-96e06f833c2d",
				Status:   http.StatusNoContent,
			},
			Action: func(c *client.Client, t *testing.T) (any, error) {
				err := c.ServiceOfferings.Delete(context.Background(), "928a32d9-8101-4b86-85a4-96e06f833c2d")
				return nil, err
			},
		},
		{
			Description: "Get service offering",
			Route: testutil.MockRoute{
				Method:   "GET",
				Endpoint: "/v3/service_offerings/928a32d9-8101-4b86-85a4-96e06f833c2d",
				Output:   g.Single(so),
				Status:   http.StatusOK},
			Expected: so,
			Action: func(c *client.Client, t *testing.T) (any, error) {
				return c.ServiceOfferings.Get(context.Background(), "928a32d9-8101-4b86-85a4-96e06f833c2d")
			},
		},
		{
			Description: "List all service offerings",
			Route: testutil.MockRoute{
				Method:   "GET",
				Endpoint: "/v3/service_offerings",
				Output:   g.Paged([]string{so}, []string{so2}),
				Status:   http.StatusOK},
			Expected: g.Array(so, so2),
			Action: func(c *client.Client, t *testing.T) (any, error) {
				return c.ServiceOfferings.ListAll(context.Background(), nil)
			},
		},
		{
			Description: "List service offerings by broker catalog IDs with other filters",
			Route: testutil.MockRoute{
				Method:      "GET",
				Endpoint:    "/v3/service_offerings",
				QueryString: "broker_catalog_ids=catalog-id-1,catalog-id-2&names=database&page=1&per_page=50&service_broker_names=broker&space_guids=adce414f-13ed-4e84-9c95-abf5208c013a",
				Output:      g.SinglePaged(so),
				Status:      http.StatusOK,
			},
			Expected: g.Array(so),
			Action: func(c *client.Client, t *testing.T) (any, error) {
				opts := client.NewServiceOfferingListOptions()
				opts.BrokerCatalogIDs.EqualTo("catalog-id-1", "catalog-id-2")
				opts.Names.EqualTo("database")
				opts.ServiceBrokerNames.EqualTo("broker")
				opts.SpaceGUIDs.EqualTo("adce414f-13ed-4e84-9c95-abf5208c013a")
				offerings, _, err := c.ServiceOfferings.List(context.Background(), opts)
				return offerings, err
			},
		},
		{
			Description: "List service offerings without a broker catalog ID filter",
			Route: testutil.MockRoute{
				Method:      "GET",
				Endpoint:    "/v3/service_offerings",
				QueryString: "page=1&per_page=50",
				Output:      g.SinglePaged(so),
				Status:      http.StatusOK,
			},
			Expected: g.Array(so),
			Action: func(c *client.Client, t *testing.T) (any, error) {
				offerings, _, err := c.ServiceOfferings.List(context.Background(), nil)
				return offerings, err
			},
		},
		{
			Description: "Update service offering",
			Route: testutil.MockRoute{
				Method:   "PATCH",
				Endpoint: "/v3/service_offerings/928a32d9-8101-4b86-85a4-96e06f833c2d",
				Output:   g.Single(so),
				Status:   http.StatusOK,
				PostForm: `{
					"metadata": {
					  "labels": {"key": "value"},
					  "annotations": {"note": "detailed information"}
					}
				  }`,
			},
			Expected: so,
			Action: func(c *client.Client, t *testing.T) (any, error) {
				r := &resource.ServiceOfferingUpdate{
					Metadata: resource.NewMetadata().
						WithLabel("", "key", "value").
						WithAnnotation("", "note", "detailed information"),
				}
				return c.ServiceOfferings.Update(context.Background(), "928a32d9-8101-4b86-85a4-96e06f833c2d", r)
			},
		},
	}
	ExecuteTests(tests, t)
}
