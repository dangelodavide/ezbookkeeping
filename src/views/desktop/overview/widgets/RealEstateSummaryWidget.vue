<template>
    <asset-summary-card
        class="h-100"
        :title="title || tt('Real Estate Summary')"
        :icon="mdiHomeCityOutline"
        :caption="caption"
        :items="summaryItems"
        :loading="loading"
        :placeholder="placeholder"
    />
</template>

<script setup lang="ts">
import AssetSummaryCard from './AssetSummaryCard.vue';

import { computed, toRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useRealEstateOverviewData } from './RealEstateOverviewData.ts';

import { mdiHomeCityOutline, mdiCashMultiple, mdiTrendingUp, mdiTrendingDown, mdiHomeOutline } from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt } = useI18n();
const { properties, placeholder, last12Months, convert, formatMoney, formatPercent, isTenantActive } = useRealEstateOverviewData(toRef(props, 'loading'));

const totals = computed(() => {
    const t = { purchase: 0, value: 0, gainPurchase: 0, gainValue: 0, collected: 0, rented: 0 };

    for (const p of properties.value) {
        t.purchase += convert(p.purchasePrice, p.currency);
        t.value += convert(p.currentValue, p.currency);

        if (!p.excludeFromGain) {
            t.gainPurchase += convert(p.purchasePrice, p.currency);
            t.gainValue += convert(p.currentValue, p.currency);
        }

        t.collected += p.payments.filter(x => last12Months.includes(x.month)).reduce((sum, x) => sum + convert(x.paid || 0, p.currency), 0);
        t.rented += p.tenants.some(x => isTenantActive(x)) ? 1 : 0;
    }

    return t;
});

const caption = computed<string>(() => {
    const t = totals.value;
    const count = properties.value.length;
    const grossYield = t.purchase > 0 ? t.collected / t.purchase * 100 : null;
    return `${count} ${tt('properties')} · ${t.rented} ${tt('rented')} · ${tt('Gross annual yield')} ${formatPercent(grossYield)}`;
});

const summaryItems = computed(() => {
    const t = totals.value;
    const gain = t.gainValue - t.gainPurchase;

    return [
        {
            title: tt('Purchase Price'),
            value: formatMoney(t.purchase),
            icon: mdiCashMultiple,
            color: 'grey'
        },
        {
            title: `${tt('Unrealized Gain')} ${formatPercent(t.gainPurchase > 0 ? gain / t.gainPurchase * 100 : null, true)}`,
            value: formatMoney(gain),
            icon: gain >= 0 ? mdiTrendingUp : mdiTrendingDown,
            color: gain >= 0 ? 'income' : 'expense'
        },
        {
            title: tt('Current Value'),
            value: formatMoney(t.value),
            icon: mdiHomeOutline,
            color: 'primary'
        }
    ];
});
</script>
