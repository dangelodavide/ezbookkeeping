<template>
    <f7-card
        class="account-overview-card no-margin-top margin-bottom"
        :class="{ 'skeleton-text': loading }"
        :style="cardStyle"
    >
        <f7-card-header class="display-block" :style="cardHeaderStyle">
            <p class="no-margin">
                <small class="card-header-content">{{ title }}</small>
            </p>
            <p class="no-margin">
                <span class="net-assets">{{ value }}</span
                ><slot name="action" :icon-style="iconStyle" />
            </p>
            <p class="no-margin">
                <small class="account-overview-info"><slot /></small>
            </p>
        </f7-card-header>
    </f7-card>
</template>
<script setup lang="ts">
import { computed } from 'vue';

import { useEnvironmentsStore } from '@/stores/environment.ts';

import type { ColorValue } from '@/core/color.ts';
import {
    DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR,
    DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR
} from '@/consts/color.ts';

import { getDisplayColor, getContrastTextColor, getContrastIconColor } from '@/lib/color.ts';

const props = defineProps<{
    loading?: boolean;
    title: string;
    value: string;
    height?: number;
    lightBackgroundColor?: ColorValue;
    darkBackgroundColor?: ColorValue;
}>();

const environmentsStore = useEnvironmentsStore();

const isDarkMode = computed<boolean>(() => environmentsStore.framework7DarkMode || false);
const backgroundColor = computed<ColorValue>(() =>
    isDarkMode.value
        ? (props.darkBackgroundColor ?? DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR)
        : (props.lightBackgroundColor ?? DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR)
);
const foregroundColor = computed<ColorValue>(() => getContrastTextColor(backgroundColor.value));
const iconColor = computed<ColorValue>(() => getContrastIconColor(backgroundColor.value));

const cardStyle = computed<Record<string, string>>(() => ({
    'background-color': getDisplayColor(backgroundColor.value),
    color: getDisplayColor(foregroundColor.value)
}));

const cardHeaderStyle = computed<Record<string, string>>(() => {
    const finalStyle: Record<string, string> = {
        color: getDisplayColor(foregroundColor.value)
    };

    if (props.height === 1) {
        finalStyle['padding-top'] = '10px';
    } else if (props.height === 2) {
        finalStyle['padding-top'] = '60px';
    } else {
        finalStyle['padding-top'] = '120px';
    }

    return finalStyle;
});

const iconStyle = computed<Record<string, string>>(() => ({
    color: getDisplayColor(iconColor.value),
    opacity: '1'
}));
</script>

<style>
.account-overview-card {
    background-color: var(--f7-color-yellow);
}

.dark .account-overview-card {
    background-color: var(--f7-theme-color);
}

.dark .account-overview-card a {
    color: var(--f7-text-color);
    opacity: 0.6;
}

.net-assets {
    font-size: 1.5em;
}

.account-overview-info {
    opacity: 0.6;
}

.account-overview-info > span {
    margin-inline-end: 4px;
}

.account-overview-info > span:last-child {
    margin-inline-end: 0;
}
</style>
