<template>
    <asset-summary-card
        class="h-100"
        :title="title || tt('Asset Summary')"
        :icon="mdiBankOutline"
        :caption="tt('format.misc.youHaveAccounts', { count: displayAccountCount })"
        :items="summaryItems"
        :loading="loading"
        :placeholder="loading && !allAccounts?.length"
    />
</template>

<script setup lang="ts">
import AssetSummaryCard from './AssetSummaryCard.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useAssetSummaryWidgetBase } from '@/views/base/overview/AssetSummaryWidgetBase.ts';

import { mdiBankOutline, mdiCreditCardOutline, mdiPiggyBankOutline } from '@mdi/js';

interface SummaryItem {
    title: string;
    value: string;
    icon: string;
    color: string;
}

defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, formatNumberToLocalizedNumerals } = useI18n();

const { allAccounts, netAssets, totalAssets, totalLiabilities } = useAssetSummaryWidgetBase('overview');

const displayAccountCount = computed<string>(() => formatNumberToLocalizedNumerals(allAccounts.value?.length ?? 0));

const summaryItems = computed<SummaryItem[]>(() => [
    {
        title: tt('Total assets'),
        value: totalAssets.value,
        icon: mdiBankOutline,
        color: 'grey'
    },
    {
        title: tt('Total liabilities'),
        value: totalLiabilities.value,
        icon: mdiCreditCardOutline,
        color: 'expense'
    },
    {
        title: tt('Net assets'),
        value: netAssets.value,
        icon: mdiPiggyBankOutline,
        color: 'primary'
    }
]);
</script>
