<template>
    <asset-summary-card
        :title="loading ? 'Net assets' : tt('Net assets')"
        :value="loading ? '0.00 USD' : netAssets"
        :height="height"
        :loading="loading"
        :light-background-color="lightBackgroundColor"
        :dark-background-color="darkBackgroundColor"
    >
        <template #action="{ iconStyle }">
            <f7-link
                class="display-inline-flex margin-inline-start-half"
                :style="iconStyle"
                :aria-label="showAccountBalance ? tt('Hide Account Balance') : tt('Show Account Balance')"
                @click="showAccountBalance = !showAccountBalance"
                v-if="scene === 'accountList'"
            >
                <f7-icon class="ebk-hide-icon" :f7="showAccountBalance ? 'eye_slash_fill' : 'eye_fill'"></f7-icon>
            </f7-link>
        </template>
        <span v-if="loading">Total assets | Total liabilities</span>
        <template v-else
            ><span>{{ tt('Total assets') }}</span
            ><span>{{ totalAssets }}</span
            ><span>|</span> <span>{{ tt('Total liabilities') }}</span
            ><span>{{ totalLiabilities }}</span></template
        >
    </asset-summary-card>
</template>
<script setup lang="ts">
import AssetSummaryCard from './AssetSummaryCard.vue';
import { useI18n } from '@/locales/helpers.ts';
import { useAssetSummaryWidgetBase } from '@/views/base/overview/AssetSummaryWidgetBase.ts';
import type { ColorValue } from '@/core/color.ts';
const props = defineProps<{
    loading: boolean;
    scene: 'overview' | 'accountList';
    height?: number;
    lightBackgroundColor?: ColorValue;
    darkBackgroundColor?: ColorValue;
}>();

const { tt } = useI18n();

const { showAccountBalance, netAssets, totalAssets, totalLiabilities } = useAssetSummaryWidgetBase(props.scene);
</script>
