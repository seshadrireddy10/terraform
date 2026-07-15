package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/servicebus/armservicebus/v2"
	"github.com/gruntwork-io/terratest/modules/core/v2/testing"
	"github.com/stretchr/testify/require"
)

func serviceBusNamespaceClientE(subscriptionID string) (*armservicebus.NamespacesClient, error) {
	return CreateServiceBusNamespacesClientContextE( //nolint:contextcheck

		//nolint:contextcheck

		//nolint:contextcheck

		// ListServiceBusNamespaceContextE lists all SB namespaces in all resource groups in the given subscription ID.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListServiceBusNamespaceWithClient lists all SB namespaces using the provided NamespacesClient.

		// ListServiceBusNamespaceContext lists all SB namespaces in all resource groups in the given subscription ID.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceNamesContextE lists names of all SB namespaces in all resource groups in the given subscription ID.
		// The ctx parameter supports cancellation and timeouts.

		// BuildNamespaceNamesList is a helper method to build a namespace name list.

		// BuildNamespaceIdsList is a helper method to build a namespace id list.

		// ListServiceBusNamespaceNamesContext lists names of all SB namespaces in all resource groups in the given subscription ID.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceIDsContextE lists IDs of all SB namespaces in all resource groups in the given subscription ID.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceIDsContext lists IDs of all SB namespaces in all resource groups in the given subscription ID.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceByResourceGroupContextE lists all SB namespaces in the given resource group.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListServiceBusNamespaceByResourceGroupContext lists all SB namespaces in the given resource group.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceNamesByResourceGroupContextE lists names of all SB namespaces in the given resource group.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceNamesByResourceGroupContext lists names of all SB namespaces in the given resource group.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceIDsByResourceGroupContextE lists IDs of all SB namespaces in the given resource group.
		// The ctx parameter supports cancellation and timeouts.

		// ListServiceBusNamespaceIDsByResourceGroupContext lists IDs of all SB namespaces in the given resource group.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListNamespaceAuthRulesContextE authenticates the namespace client and enumerates all values to get a list
		// of authorization rules for the given namespace name, automatically crossing page boundaries as required.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListNamespaceAuthRulesContext authenticates the namespace client and enumerates all values to get a list
		// of authorization rules for the given namespace name, automatically crossing page boundaries as required.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListNamespaceTopicsContextE authenticates the topic client and enumerates all values,
		// automatically crossing page boundaries as required.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListNamespaceTopicsContext authenticates the topic client and enumerates all values,
		// automatically crossing page boundaries as required.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListTopicSubscriptionsContextE authenticates the subscriptions client and enumerates all values,
		// automatically crossing page boundaries as required.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListTopicSubscriptionsContext authenticates the subscriptions client and enumerates all values,
		// automatically crossing page boundaries as required.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		// ListTopicSubscriptionsNameContextE authenticates the subscriptions client and enumerates all values to get
		// a list of subscriptions for the given topic name, automatically crossing page boundaries as required.
		// The ctx parameter supports cancellation and timeouts.

		//nolint:contextcheck

		// ListTopicSubscriptionsNameContext authenticates the subscriptions client and enumerates all values to get
		// a list of subscriptions for the given topic name, automatically crossing page boundaries as required.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		context.Background(), subscriptionID)
}

func serviceBusTopicClientE(subscriptionID string) (*armservicebus.TopicsClient, error) {
	return CreateServiceBusTopicsClientContextE(

		// ListTopicAuthRulesContextE authenticates the topic client and enumerates all values to get a list
		// of authorization rules for the given topic name, automatically crossing page boundaries as required.
		// The ctx parameter supports cancellation and timeouts.

		context.Background(), subscriptionID)
}

func serviceBusSubscriptionsClientE(subscriptionID string) (*armservicebus.SubscriptionsClient, error) {
	return CreateServiceBusSubscriptionsClientContextE(

		//nolint:contextcheck

		// ListTopicAuthRulesContext authenticates the topic client and enumerates all values to get a list
		// of authorization rules for the given topic name, automatically crossing page boundaries as required.
		// This function would fail the test if there is an error.
		// The ctx parameter supports cancellation and timeouts.

		context.Background(), subscriptionID)
}

func ListServiceBusNamespaceContextE(ctx context.Context, subscriptionID string) ([]*armservicebus.SBNamespace, error) {
	nsClient, err := serviceBusNamespaceClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	return ListServiceBusNamespaceWithClient(ctx, nsClient)
}

func ListServiceBusNamespaceWithClient(ctx context.Context, client *armservicebus.NamespacesClient) ([]*armservicebus.SBNamespace, error) {
	pager := client.NewListPager(nil)

	var results []*armservicebus.SBNamespace

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		results = append(results, page.Value...)
	}

	return results, nil
}

func ListServiceBusNamespaceContext(t testing.TestingT, ctx context.Context, subscriptionID string) []*armservicebus.SBNamespace {
	t.Helper()

	results, err := ListServiceBusNamespaceContextE(ctx, subscriptionID)
	require.NoError(t, err)

	return results
}

func ListServiceBusNamespaceNamesContextE(ctx context.Context, subscriptionID string) ([]string, error) {
	sbNamespace, err := ListServiceBusNamespaceContextE(ctx, subscriptionID)
	if err != nil {
		return nil, err
	}

	results := BuildNamespaceNamesList(sbNamespace)

	return results, nil
}

func BuildNamespaceNamesList(sbNamespace []*armservicebus.SBNamespace) []string {
	results := make([]string, 0, len(sbNamespace))

	for _, namespace := range sbNamespace {
		if namespace == nil || namespace.Name == nil {
			continue
		}

		results = append(results, *namespace.Name)
	}

	return results
}

func BuildNamespaceIdsList(sbNamespace []*armservicebus.SBNamespace) []string {
	results := make([]string, 0, len(sbNamespace))

	for _, namespace := range sbNamespace {
		if namespace == nil || namespace.ID == nil {
			continue
		}

		results = append(results, *namespace.ID)
	}

	return results
}

func ListServiceBusNamespaceNamesContext(t testing.TestingT, ctx context.Context, subscriptionID string) []string {
	t.Helper()

	results, err := ListServiceBusNamespaceNamesContextE(ctx, subscriptionID)
	require.NoError(t, err)

	return results
}

func ListServiceBusNamespaceIDsContextE(ctx context.Context, subscriptionID string) ([]string, error) {
	sbNamespace, err := ListServiceBusNamespaceContextE(ctx, subscriptionID)
	if err != nil {
		return nil, err
	}

	results := BuildNamespaceIdsList(sbNamespace)

	return results, nil
}

func ListServiceBusNamespaceIDsContext(t testing.TestingT, ctx context.Context, subscriptionID string) []string {
	t.Helper()

	results, err := ListServiceBusNamespaceIDsContextE(ctx, subscriptionID)
	require.NoError(t, err)

	return results
}

func ListServiceBusNamespaceByResourceGroupContextE(ctx context.Context, subscriptionID string, resourceGroup string) ([]*armservicebus.SBNamespace, error) {
	nsClient, err := serviceBusNamespaceClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := nsClient.NewListByResourceGroupPager(resourceGroup, nil)

	var results []*armservicebus.SBNamespace

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		results = append(results, page.Value...)
	}

	return results, nil
}

func ListServiceBusNamespaceByResourceGroupContext(t testing.TestingT, ctx context.Context, subscriptionID string, resourceGroup string) []*armservicebus.SBNamespace {
	t.Helper()

	results, err := ListServiceBusNamespaceByResourceGroupContextE(ctx, subscriptionID, resourceGroup)
	require.NoError(t, err)

	return results
}

func ListServiceBusNamespaceNamesByResourceGroupContextE(ctx context.Context, subscriptionID string, resourceGroup string) ([]string, error) {
	sbNamespace, err := ListServiceBusNamespaceByResourceGroupContextE(ctx, subscriptionID, resourceGroup)
	if err != nil {
		return nil, err
	}

	results := BuildNamespaceNamesList(sbNamespace)

	return results, nil
}

func ListServiceBusNamespaceNamesByResourceGroupContext(t testing.TestingT, ctx context.Context, subscriptionID string, resourceGroup string) []string {
	t.Helper()

	results, err := ListServiceBusNamespaceNamesByResourceGroupContextE(ctx, subscriptionID, resourceGroup)
	require.NoError(t, err)

	return results
}

func ListServiceBusNamespaceIDsByResourceGroupContextE(ctx context.Context, subscriptionID string, resourceGroup string) ([]string, error) {
	sbNamespace, err := ListServiceBusNamespaceByResourceGroupContextE(ctx, subscriptionID, resourceGroup)
	if err != nil {
		return nil, err
	}

	results := BuildNamespaceIdsList(sbNamespace)

	return results, nil
}

func ListServiceBusNamespaceIDsByResourceGroupContext(t testing.TestingT, ctx context.Context, subscriptionID string, resourceGroup string) []string {
	t.Helper()

	results, err := ListServiceBusNamespaceIDsByResourceGroupContextE(ctx, subscriptionID, resourceGroup)
	require.NoError(t, err)

	return results
}

func ListNamespaceAuthRulesContextE(ctx context.Context, subscriptionID string, namespace string, resourceGroup string) ([]string, error) {
	nsClient, err := serviceBusNamespaceClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := nsClient.NewListAuthorizationRulesPager(resourceGroup, namespace, nil)

	var results []string

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, rule := range page.Value {
			if rule == nil || rule.Name == nil {
				continue
			}

			results = append(results, *rule.Name)
		}
	}

	return results, nil
}

func ListNamespaceAuthRulesContext(t testing.TestingT, ctx context.Context, subscriptionID string, namespace string, resourceGroup string) []string {
	t.Helper()

	results, err := ListNamespaceAuthRulesContextE(ctx, subscriptionID, namespace, resourceGroup)
	require.NoError(t, err)

	return results
}

func ListNamespaceTopicsContextE(ctx context.Context, subscriptionID string, namespace string, resourceGroup string) ([]*armservicebus.SBTopic, error) {
	tClient, err := serviceBusTopicClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := tClient.NewListByNamespacePager(resourceGroup, namespace, nil)

	var results []*armservicebus.SBTopic

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		results = append(results, page.Value...)
	}

	return results, nil
}

func ListNamespaceTopicsContext(t testing.TestingT, ctx context.Context, subscriptionID string, namespace string, resourceGroup string) []*armservicebus.SBTopic {
	t.Helper()

	results, err := ListNamespaceTopicsContextE(ctx, subscriptionID, namespace, resourceGroup)
	require.NoError(t, err)

	return results
}

func ListTopicSubscriptionsContextE(ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) ([]*armservicebus.SBSubscription, error) {
	sClient, err := serviceBusSubscriptionsClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := sClient.NewListByTopicPager(resourceGroup, namespace, topicName, nil)

	var results []*armservicebus.SBSubscription

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		results = append(results, page.Value...)
	}

	return results, nil
}

func ListTopicSubscriptionsContext(t testing.TestingT, ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) []*armservicebus.SBSubscription {
	t.Helper()

	results, err := ListTopicSubscriptionsContextE(ctx, subscriptionID, namespace, resourceGroup, topicName)
	require.NoError(t, err)

	return results
}

func ListTopicSubscriptionsNameContextE(ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) ([]string, error) {
	sClient, err := serviceBusSubscriptionsClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := sClient.NewListByTopicPager(resourceGroup, namespace, topicName, nil)

	var results []string

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, sub := range page.Value {
			if sub == nil || sub.Name == nil {
				continue
			}

			results = append(results, *sub.Name)
		}
	}

	return results, nil
}

func ListTopicSubscriptionsNameContext(t testing.TestingT, ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) []string {
	t.Helper()

	results, err := ListTopicSubscriptionsNameContextE(ctx, subscriptionID, namespace, resourceGroup, topicName)
	require.NoError(t, err)

	return results
}

func ListTopicAuthRulesContextE(ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) ([]string, error) {
	tClient, err := serviceBusTopicClientE(subscriptionID)
	if err != nil {
		return nil, err
	}

	pager := tClient.NewListAuthorizationRulesPager(resourceGroup, namespace, topicName, nil)

	var results []string

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, rule := range page.Value {
			if rule == nil || rule.Name == nil {
				continue
			}

			results = append(results, *rule.Name)
		}
	}

	return results, nil
}

func ListTopicAuthRulesContext(t testing.TestingT, ctx context.Context, subscriptionID string, namespace string, resourceGroup string, topicName string) []string {
	t.Helper()

	results, err := ListTopicAuthRulesContextE(ctx, subscriptionID, namespace, resourceGroup, topicName)
	require.NoError(t, err)

	return results
}
