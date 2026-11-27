<template>
    <v-card class="overview-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Current Value by Property')" :icon="mdiChartDonut" />
        </template>

        <div class="real-estate-composition-widget">
            <div class="real-estate-composition-widget__chart">
                <v-chart autoresize class="w-100 h-100" :option="chartOption" :update-options="{ notMerge: true }" />
            </div>
            <div class="real-estate-composition-widget__legend overview-widget__body pt-0">
                <div class="overview-widget__detail-row overview-widget__caption py-1" :key="item.id" v-for="(item, idx) in items">
                    <span class="text-truncate"><span class="overview-widget__dot" :style="{ backgroundColor: getColor(idx) }"></span>{{ item.name }}</span>
                    <span class="overview-widget__amount text-truncate">{{ formatPercent(total > 0 ? item.value / total * 100 : null) }}</span>
                </div>
                <div class="overview-widget__caption" v-if="!items.length && !placeholder">{{ tt('No available property') }}</div>
            </div>
        </div>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed, toRef } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useRealEstateOverviewData } from './RealEstateOverviewData.ts';

import { ThemeType } from '@/core/theme.ts';

import { mdiChartDonut } from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt } = useI18n();
const theme = useTheme();
const settingsStore = useSettingsStore();
const { properties, placeholder, convert, formatMoney, formatPercent } = useRealEstateOverviewData(toRef(props, 'loading'));

const items = computed(() => properties.value
    .map(p => ({ id: p.id, name: p.name, value: convert(p.currentValue, p.currency) }))
    .filter(i => i.value > 0)
    .sort((a, b) => b.value - a.value));

const total = computed<number>(() => items.value.reduce((sum, i) => sum + i.value, 0));

function getColor(idx: number): string {
    const colors = settingsStore.chartColorList;
    return `#${colors[idx % colors.length]}`;
}

const chartOption = computed(() => ({
    tooltip: {
        trigger: 'item',
        backgroundColor: theme.global.name.value === ThemeType.Dark ? '#333' : '#fff',
        borderColor: theme.global.name.value === ThemeType.Dark ? '#333' : '#fff',
        textStyle: { color: theme.global.name.value === ThemeType.Dark ? '#eee' : '#333' },
        formatter: (p: { name: string, value: number, percent: number }) => `${p.name}<br/><b>${formatMoney(p.value)}</b> (${formatPercent(p.percent)})`
    },
    series: [{
        type: 'pie',
        radius: ['55%', '85%'],
        label: { show: false },
        itemStyle: { borderColor: theme.global.name.value === ThemeType.Dark ? '#1e1e1e' : '#fff', borderWidth: 2 },
        data: items.value.map((i, idx) => ({ name: i.name, value: i.value, itemStyle: { color: getColor(idx) } }))
    }]
}));
</script>

<style>
.real-estate-composition-widget {
    display: flex;
    flex: 1 1 auto;
    min-height: 0;
    gap: 8px;
    padding: 0 8px 8px;
}

.real-estate-composition-widget__chart {
    flex: 0 0 40%;
    min-width: 0;
    min-height: 0;
}

.real-estate-composition-widget__legend {
    flex: 1 1 auto;
    min-width: 0;
    align-self: center;
    max-height: 100%;
}
</style>
