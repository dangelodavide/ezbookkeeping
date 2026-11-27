<template>
    <v-card class="overview-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Rent Collected in the Last 12 Months')" :icon="mdiChartBar" />
        </template>

        <div class="real-estate-widget-chart">
            <v-chart autoresize class="w-100 h-100" :option="chartOption" :update-options="{ notMerge: true }" />
        </div>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed, toRef } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { useRealEstateOverviewData } from './RealEstateOverviewData.ts';

import { ThemeType } from '@/core/theme.ts';
import { getExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';

import { mdiChartBar } from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt } = useI18n();
const theme = useTheme();
const userStore = useUserStore();
const { properties, last12Months, formatMoney, formatCompact, getMonthAmounts } = useRealEstateOverviewData(toRef(props, 'loading'));

const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);

const chartOption = computed(() => {
    const due = last12Months.map(m => properties.value.reduce((sum, p) => sum + getMonthAmounts(p, m).due, 0));
    const paid = last12Months.map(m => properties.value.reduce((sum, p) => sum + getMonthAmounts(p, m).paid, 0));
    const colors = getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode.value);
    const muted = isDarkMode.value ? '#5a5a5a' : '#d6d6d6';
    const label = isDarkMode.value ? '#888888' : '#999999';

    return {
        tooltip: {
            trigger: 'axis',
            axisPointer: { type: 'shadow' },
            backgroundColor: isDarkMode.value ? '#333' : '#fff',
            borderColor: isDarkMode.value ? '#333' : '#fff',
            textStyle: { color: isDarkMode.value ? '#eee' : '#333' },
            valueFormatter: (v: number) => formatMoney(v)
        },
        grid: { left: 4, right: 8, top: 8, bottom: 4, containLabel: true },
        xAxis: {
            type: 'category',
            data: last12Months.map(m => new Date(Number(m.substring(0, 4)), Number(m.substring(5, 7)) - 1, 1).toLocaleDateString(undefined, { month: 'short' })),
            axisLabel: { color: label, fontSize: 10 },
            axisTick: { show: false }
        },
        yAxis: {
            type: 'value',
            axisLabel: { color: label, fontSize: 10, formatter: (v: number) => formatCompact(v) },
            splitLine: { lineStyle: { color: isDarkMode.value ? '#333' : '#f0f0f0' } }
        },
        series: [
            { name: tt('Due'), type: 'bar', barGap: '-100%', data: due, itemStyle: { color: muted, borderRadius: [3, 3, 0, 0] } },
            { name: tt('Collected'), type: 'bar', data: paid, itemStyle: { color: colors.incomeAmountColor, borderRadius: [3, 3, 0, 0] } }
        ]
    };
});
</script>

<style>
.real-estate-widget-chart {
    flex: 1 1 auto;
    min-height: 0;
    padding: 0 12px 8px;
}
</style>
