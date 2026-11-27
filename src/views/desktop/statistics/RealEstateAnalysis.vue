<template>
    <v-card min-height="780">
        <template #title>
            <div class="title-and-toolbar d-flex align-center">
                <span>{{ tt('Statistics & Analysis') }}</span>
                <v-btn-group class="ms-4" color="default" density="comfortable" variant="outlined" divided v-if="currentDataType.periodBased">
                    <v-btn class="button-icon-with-direction" :icon="mdiArrowLeft"
                           :aria-label="tt('Previous Period')" :disabled="loading || !canShiftPeriod(-1)"
                           @click="shiftPeriod(-1)"/>
                    <v-menu location="bottom" max-height="500">
                        <template #activator="{ props: menuProps }">
                            <v-btn :disabled="loading" v-bind="menuProps">{{ getPeriodName(period) }}</v-btn>
                        </template>
                        <v-list :selected="[period]">
                            <v-list-item class="cursor-pointer" :key="p" :value="p"
                                         :append-icon="period === p ? mdiCheck : undefined"
                                         :title="getPeriodName(p)"
                                         v-for="p in allPeriods"
                                         @click="period = p"></v-list-item>
                        </v-list>
                    </v-menu>
                    <v-btn class="button-icon-with-direction" :icon="mdiArrowRight"
                           :aria-label="tt('Next Period')" :disabled="loading || !canShiftPeriod(1)"
                           @click="shiftPeriod(1)"/>
                </v-btn-group>
                <v-btn density="compact" color="default" variant="text" class="ms-2"
                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload">
                    <template #loader>
                        <v-progress-circular indeterminate size="20"/>
                    </template>
                    <v-icon :icon="mdiRefresh" size="24" />
                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                </v-btn>
                <v-spacer/>
                <v-btn color="default" variant="outlined" :prepend-icon="mdiHomeCityOutline" to="/property/list">{{ tt('Real Estate List') }}</v-btn>
            </div>
        </template>

        <v-card-text class="statistics-overview-title pt-0" :class="{ 'disabled': loading }" v-if="loading || hasData">
            <template :key="item.title" v-for="(item, idx) in overview">
                <span class="statistics-subtitle" :class="{ 'ms-6': idx > 0 }">{{ item.title }}</span>
                <span class="statistics-overview-amount ms-3" :class="item.cls" v-if="!loading">{{ item.value }}</span>
                <v-skeleton-loader class="skeleton-no-margin ms-3 mb-2" width="120px" type="text" :loading="true" v-else></v-skeleton-loader>
            </template>
        </v-card-text>
        <v-card-text class="statistics-overview-title pt-0" v-else>
            <span class="statistics-subtitle statistics-overview-empty-tip">{{ properties.length ? tt('No data') : tt('No available property') }}</span>
        </v-card-text>

        <v-card-text class="py-0" :class="{ 'readonly': loading }" v-if="chartType === RealEstateChartType.Pie">
            <pie-chart :items="pieItems" :value-type="ChartValueType.Amount" :show-value="true" :show-percent="true"
                       :default-currency="defaultCurrency" />
        </v-card-text>

        <v-card-text class="py-0" :class="{ 'readonly': loading }" v-else-if="chartType === RealEstateChartType.Bar">
            <v-list class="py-0" rounded lines="two" v-if="sortedItems.length">
                <template :key="item.id" v-for="(item, idx) in sortedItems">
                    <v-list-item class="ps-0" density="comfortable">
                        <template #prepend>
                            <v-icon class="me-0" size="34" :icon="mdiSquareRounded" :color="getItemColor(idx)" />
                        </template>
                        <div class="statistics-list-item d-flex flex-column ms-2">
                            <div class="d-flex">
                                <span>{{ item.name }}</span>
                                <small class="statistics-percent" v-if="!currentIsPercent && barTotal > 0 && item.value >= 0">{{ formatPercent(item.value / barTotal * 100) }}</small>
                                <v-spacer/>
                                <span class="statistics-amount" :class="getValueClass(item.value)">{{ formatItemValue(item.value) }}</span>
                            </div>
                            <div class="mt-1">
                                <v-progress-linear :color="item.value < 0 ? amountColors.expenseAmountColor : getItemColor(idx)"
                                                   :bg-color="isDarkMode ? '#444444' : '#f8f8f8'" :bg-opacity="1"
                                                   :model-value="barMax > 0 ? Math.abs(item.value) / barMax * 100 : 0"
                                                   :height="4"></v-progress-linear>
                            </div>
                        </div>
                    </v-list-item>
                    <v-divider v-if="idx !== sortedItems.length - 1"/>
                </template>
            </v-list>
        </v-card-text>

        <v-card-text class="py-0 mt-2" :class="{ 'readonly': loading }" v-else>
            <v-chart autoresize class="real-estate-axis-chart" :option="axisChartOption" :update-options="{ notMerge: true }" />
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';

import { ThemeType } from '@/core/theme.ts';
import { ChartValueType, type CategoricalChartSourceDataItem } from '@/core/chart.ts';
import type { PropertyInfoResponse } from '@/models/property.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';
import services from '@/lib/services.ts';

import {
    RealEstateChartType,
    RealEstateSortingType,
    getRealEstateDataType
} from './realEstateAnalysis.ts';

import {
    mdiArrowLeft,
    mdiArrowRight,
    mdiCheck,
    mdiRefresh,
    mdiSquareRounded,
    mdiHomeCityOutline
} from '@mdi/js';

const props = defineProps<{
    dataType: number;
    chartType: number;
    sortingType: number;
}>();

const emit = defineEmits<{
    (e: 'error', error: unknown): void;
    (e: 'update:loading', value: boolean): void;
}>();

const LAST_12_MONTHS = 'last12';

const PROPERTY_TYPE_NAMES: Record<number, string> = {
    1: 'Apartments',
    2: 'Commercial Units',
    3: 'Garages',
    4: 'Other Properties'
};

interface ValueItem {
    id: string;
    name: string;
    value: number; // minor units (cents) or percent
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatNumberToLocalizedNumerals } = useI18n();
const theme = useTheme();
const userStore = useUserStore();
const settingsStore = useSettingsStore();
const exchangeRatesStore = useExchangeRatesStore();

const today = new Date();
const currentYear = today.getFullYear().toString();

const loading = ref<boolean>(true);
const properties = ref<PropertyInfoResponse[]>([]);
const period = ref<string>(LAST_12_MONTHS);

const currentDataType = computed(() => getRealEstateDataType(props.dataType));
const currentIsPercent = computed<boolean>(() => props.dataType === 7);
const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);
const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode.value));
const textColor = computed<string>(() => isDarkMode.value ? '#eeeeee' : '#333333');
const mutedColor = computed<string>(() => isDarkMode.value ? '#888888' : '#999999');
const splitLineColor = computed<string>(() => isDarkMode.value ? '#3a3a3a' : '#eeeeee');

const allPeriods = computed<string[]>(() => {
    const years = new Set<string>([currentYear]);

    for (const p of properties.value) {
        for (const payment of p.payments) {
            years.add(payment.month.substring(0, 4));
        }
    }

    return [LAST_12_MONTHS, ...[...years].sort().reverse()];
});

const periodMonths = computed<string[]>(() => {
    if (period.value === LAST_12_MONTHS) {
        return Array.from({ length: 12 }, (_, i) => toDateText(new Date(today.getFullYear(), today.getMonth() - 11 + i, 1)).substring(0, 7));
    }

    return Array.from({ length: 12 }, (_, i) => `${period.value}-${(i + 1).toString().padStart(2, '0')}`);
});

function sumPayments(p: PropertyInfoResponse, getValue: (due: number, paid: number) => number): number {
    const months = periodMonths.value;
    return p.payments.filter(x => months.includes(x.month)).reduce((sum, x) => sum + convert(getValue(x.due || 0, x.paid || 0), p.currency), 0);
}

const items = computed<ValueItem[]>(() => {
    const ps = properties.value;

    switch (props.dataType) {
        case 1: {
            const byType: Record<number, number> = {};
            ps.forEach(p => byType[p.type] = (byType[p.type] ?? 0) + convert(p.currentValue, p.currency));
            return Object.keys(byType).map(t => ({ id: t, name: tt(PROPERTY_TYPE_NAMES[Number(t)] ?? 'Other Properties'), value: byType[Number(t)] ?? 0 }));
        }
        case 2:
        case 3:
            return ps.map(p => ({ id: p.id, name: p.name, value: convert(p.currentValue, p.currency) }));
        case 4:
            return ps.filter(p => !p.excludeFromGain).map(p => ({ id: p.id, name: p.name, value: convert(p.currentValue - p.purchasePrice, p.currency) }));
        case 5:
            return ps.map(p => ({ id: p.id, name: p.name, value: sumPayments(p, (_, paid) => paid) }));
        case 6:
            return ps.map(p => ({ id: p.id, name: p.name, value: sumPayments(p, (due, paid) => Math.max(due - paid, 0)) }));
        case 7:
            return ps.map(p => ({ id: p.id, name: p.name, value: p.purchasePrice > 0 ? sumPayments(p, (_, paid) => paid) / convert(p.purchasePrice, p.currency) * 100 : 0 }));
        default:
            return [];
    }
});

const sortedItems = computed<ValueItem[]>(() => {
    const list = [...items.value];

    if (props.sortingType === RealEstateSortingType.Name) {
        list.sort((a, b) => a.name.localeCompare(b.name));
    } else {
        list.sort((a, b) => b.value - a.value);
    }

    return list;
});

const barTotal = computed<number>(() => items.value.reduce((sum, i) => sum + Math.max(i.value, 0), 0));
const barMax = computed<number>(() => items.value.reduce((max, i) => Math.max(max, Math.abs(i.value)), 0));

const pieItems = computed<CategoricalChartSourceDataItem[]>(() => sortedItems.value
    .filter(i => i.value > 0)
    .map(i => ({ id: i.id, name: i.name, value: parseBigDecimal(Math.round(i.value)) })));

const monthlyRent = computed(() => {
    const months = periodMonths.value;
    const due = months.map(() => 0);
    const paid = months.map(() => 0);

    for (const p of properties.value) {
        for (const payment of p.payments) {
            const idx = months.indexOf(payment.month);

            if (idx >= 0) {
                due[idx] = (due[idx] ?? 0) + convert(payment.due || 0, p.currency);
                paid[idx] = (paid[idx] ?? 0) + convert(payment.paid || 0, p.currency);
            }
        }
    }

    return { due, paid };
});

const hasData = computed<boolean>(() => {
    if (props.dataType === 8) {
        return monthlyRent.value.due.some(v => v > 0) || monthlyRent.value.paid.some(v => v > 0);
    }

    return items.value.some(i => i.value !== 0);
});

const overview = computed<{ title: string, value: string, cls?: string }[]>(() => {
    const ps = properties.value;
    const total = items.value.reduce((sum, i) => sum + i.value, 0);

    switch (props.dataType) {
        case 1:
        case 2:
            return [{ title: tt('Current Value'), value: formatMoney(total) }];
        case 3: {
            const purchase = ps.reduce((sum, p) => sum + convert(p.purchasePrice, p.currency), 0);
            return [
                { title: tt('Purchase Price'), value: formatMoney(purchase) },
                { title: tt('Current Value'), value: formatMoney(total) }
            ];
        }
        case 4: {
            const purchase = ps.filter(p => !p.excludeFromGain).reduce((sum, p) => sum + convert(p.purchasePrice, p.currency), 0);
            return [{ title: tt('Unrealized Gain'), value: `${formatMoney(total)} (${formatPercent(purchase > 0 ? total / purchase * 100 : null, true)})`, cls: getValueClass(total) }];
        }
        case 5:
            return [{ title: tt('Collected'), value: formatMoney(total), cls: 'text-income' }];
        case 6:
            return [{ title: tt('To be collected'), value: formatMoney(total), cls: total > 0 ? 'text-expense' : '' }];
        case 7: {
            const collected = ps.reduce((sum, p) => sum + sumPayments(p, (_, paid) => paid), 0);
            const purchase = ps.reduce((sum, p) => sum + convert(p.purchasePrice, p.currency), 0);
            return [{ title: tt('Gross annual yield'), value: formatPercent(purchase > 0 ? collected / purchase * 100 : null) }];
        }
        case 8: {
            const due = monthlyRent.value.due.reduce((a, b) => a + b, 0);
            const paid = monthlyRent.value.paid.reduce((a, b) => a + b, 0);
            return [
                { title: tt('Due'), value: formatMoney(due) },
                { title: tt('Collected'), value: formatMoney(paid), cls: 'text-income' },
                { title: tt('Collection Rate'), value: formatPercent(due > 0 ? paid / due * 100 : null) }
            ];
        }
        default:
            return [];
    }
});

const axisChartOption = computed(() => {
    const valueFormatter = (v: number) => currentIsPercent.value ? formatPercent(v) : formatMoney(v);
    const base = {
        tooltip: {
            trigger: 'axis',
            axisPointer: { type: props.chartType === RealEstateChartType.Area ? 'line' : 'shadow' },
            backgroundColor: isDarkMode.value ? '#333' : '#fff',
            borderColor: isDarkMode.value ? '#333' : '#fff',
            textStyle: { color: textColor.value },
            valueFormatter
        },
        legend: { top: 0, textStyle: { color: textColor.value } },
        grid: { left: 8, right: 16, top: 40, bottom: 8, containLabel: true },
        yAxis: {
            type: 'value',
            axisLabel: { color: mutedColor.value, formatter: (v: number) => currentIsPercent.value ? `${v} %` : formatCompact(v) },
            splitLine: { lineStyle: { color: splitLineColor.value } }
        }
    };

    if (props.dataType === 8) {
        const { due, paid } = monthlyRent.value;
        const area = props.chartType === RealEstateChartType.Area;
        const seriesType = area ? 'line' : 'bar';

        return {
            ...base,
            xAxis: { type: 'category', boundaryGap: !area, data: periodMonths.value.map(m => formatMonth(m)), axisLabel: { color: mutedColor.value } },
            series: [
                { name: tt('Due'), type: seriesType, data: due, smooth: area, itemStyle: { color: mutedColor.value }, areaStyle: area ? { opacity: 0.2 } : undefined },
                { name: tt('Collected'), type: seriesType, data: paid, smooth: area, itemStyle: { color: amountColors.value.incomeAmountColor }, areaStyle: area ? { opacity: 0.3 } : undefined },
                { name: tt('To be collected'), type: 'line', smooth: true, data: due.map((d, i) => Math.max(d - (paid[i] ?? 0), 0)), itemStyle: { color: amountColors.value.expenseAmountColor } }
            ]
        };
    }

    const list = sortedItems.value;
    const xAxis = { type: 'category', data: list.map(i => i.name), axisLabel: { color: mutedColor.value, interval: 0, overflow: 'truncate', width: 100 } };

    if (props.dataType === 3) {
        const byId: Record<string, PropertyInfoResponse> = {};
        properties.value.forEach(p => byId[p.id] = p);

        return {
            ...base,
            xAxis,
            series: [
                { name: tt('Purchase Price'), type: 'bar', data: list.map(i => byId[i.id] ? convert(byId[i.id]!.purchasePrice, byId[i.id]!.currency) : 0), itemStyle: { color: mutedColor.value } },
                { name: tt('Current Value'), type: 'bar', data: list.map(i => i.value), itemStyle: { color: theme.current.value.colors.primary } }
            ]
        };
    }

    return {
        ...base,
        legend: undefined,
        grid: { ...base.grid, top: 24 },
        xAxis,
        series: [{
            name: tt(currentDataType.value.name),
            type: 'bar',
            data: list.map((i, idx) => ({ value: i.value, itemStyle: { color: i.value < 0 ? amountColors.value.expenseAmountColor : getItemColor(idx) } })),
            label: { show: true, position: 'top', color: textColor.value, formatter: (p: { value: number }) => currentIsPercent.value ? formatPercent(p.value) : formatCompact(p.value) }
        }]
    };
});

function toDateText(date: Date): string {
    return `${date.getFullYear()}-${(date.getMonth() + 1).toString().padStart(2, '0')}-${date.getDate().toString().padStart(2, '0')}`;
}

function convert(amount: number, currency: string): number {
    if (!amount || currency === defaultCurrency.value) {
        return amount || 0;
    }

    const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(amount), currency, defaultCurrency.value);
    return exchanged ? exchanged.truncate().toSafeIntegerNumber() : 0;
}

function getItemColor(idx: number): string {
    const colors = settingsStore.chartColorList;
    return `#${colors[idx % colors.length]}`;
}

function getValueClass(value: number): string {
    if (props.dataType === 4) {
        return value >= 0 ? 'text-income' : 'text-expense';
    }

    return '';
}

function formatItemValue(value: number): string {
    return currentIsPercent.value ? formatPercent(value) : formatMoney(value);
}

function formatMoney(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(Math.round(cents)), defaultCurrency.value);
}

function formatCompact(cents: number): string {
    const value = cents / 100;

    if (Math.abs(value) >= 1000000) {
        return `${formatNumberToLocalizedNumerals(value / 1000000, 1)}M`;
    } else if (Math.abs(value) >= 1000) {
        return `${formatNumberToLocalizedNumerals(value / 1000, 0)}k`;
    }

    return formatNumberToLocalizedNumerals(value, 0);
}

function formatPercent(value: number | null, signed?: boolean): string {
    if (value === null) {
        return '— %';
    }

    return `${signed && value > 0 ? '+' : ''}${formatNumberToLocalizedNumerals(value, 2)} %`;
}

function formatMonth(month: string): string {
    const [year, mon] = month.split('-');
    return new Date(Number(year), Number(mon) - 1, 1).toLocaleDateString(undefined, { month: 'short', year: 'numeric' });
}

function getPeriodName(p: string): string {
    if (p === LAST_12_MONTHS) {
        return tt('Last 12 months');
    } else if (p === currentYear) {
        return tt('This year');
    }

    return p;
}

function canShiftPeriod(direction: number): boolean {
    const idx = allPeriods.value.indexOf(period.value);
    const target = idx - direction; // list is newest first
    return target >= 0 && target < allPeriods.value.length;
}

function shiftPeriod(direction: number): void {
    if (canShiftPeriod(direction)) {
        period.value = allPeriods.value[allPeriods.value.indexOf(period.value) - direction]!;
    }
}

function reload(): void {
    loading.value = true;

    services.getAllProperties().then(response => {
        properties.value = response.data?.result ?? [];
        loading.value = false;
    }).catch(error => {
        loading.value = false;
        emit('error', error);
    });
}

watch(loading, value => emit('update:loading', value));

defineExpose({ reload });

reload();
</script>

<style>
.real-estate-axis-chart {
    width: 100%;
    height: 650px;
}
</style>
