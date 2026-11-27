<template>
    <v-card class="overview-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('This Month\'s Rent')" :icon="mdiCashClock" />
        </template>

        <v-card-text class="overview-widget__body">
            <div class="text-truncate" v-if="!placeholder">
                <span class="overview-widget__amount text-headline-small text-income">{{ formatMoney(totals.paid) }}</span>
                <span class="overview-widget__caption ms-2">/ {{ formatMoney(totals.due) }}</span>
            </div>
            <v-skeleton-loader class="skeleton-no-margin pt-2 mb-2" type="text" width="140px" :loading="true" v-else></v-skeleton-loader>
            <div class="overview-widget__caption d-flex justify-space-between mt-2">
                <span>{{ tt('Collected') }}</span>
                <span class="font-weight-medium">{{ formatPercent(collectedPercent) }}</span>
            </div>
            <v-progress-linear class="mt-2" color="income" rounded height="6" :model-value="collectedPercent ?? 0" />
            <div class="mt-3">
                <div class="overview-widget__detail-row overview-widget__caption" :key="item.id" v-for="item in pendingItems">
                    <span class="text-truncate">{{ item.name }}</span>
                    <span class="overview-widget__amount text-expense text-truncate">{{ formatMoney(item.outstanding) }}</span>
                </div>
                <div class="overview-widget__caption" v-if="!placeholder && !pendingItems.length">
                    {{ totals.due > 0 ? tt('All rent for this month has been collected') : tt('No rent due this month') }}
                </div>
                <div class="overview-widget__caption" v-if="hiddenPendingCount > 0">+{{ hiddenPendingCount }} {{ tt('more') }}</div>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed, toRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useRealEstateOverviewData } from './RealEstateOverviewData.ts';

import { mdiCashClock } from '@mdi/js';

const MAX_PENDING_ITEMS = 3;

const props = defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt } = useI18n();
const { properties, placeholder, currentMonth, formatMoney, formatPercent, getMonthAmounts } = useRealEstateOverviewData(toRef(props, 'loading'));

const monthItems = computed(() => properties.value.map(p => {
    const { due, paid } = getMonthAmounts(p, currentMonth);
    return { id: p.id, name: p.name, due, paid, outstanding: Math.max(due - paid, 0) };
}));

const totals = computed(() => monthItems.value.reduce((t, i) => ({ due: t.due + i.due, paid: t.paid + i.paid }), { due: 0, paid: 0 }));
const collectedPercent = computed<number | null>(() => totals.value.due > 0 ? Math.min(totals.value.paid / totals.value.due * 100, 100) : null);
const allPendingItems = computed(() => monthItems.value.filter(i => i.outstanding > 0).sort((a, b) => b.outstanding - a.outstanding));
const pendingItems = computed(() => allPendingItems.value.slice(0, MAX_PENDING_ITEMS));
const hiddenPendingCount = computed<number>(() => Math.max(allPendingItems.value.length - MAX_PENDING_ITEMS, 0));
</script>
