<template>
    <v-card class="overview-widget asset-summary-widget" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title" :icon="icon" />
        </template>

        <v-card-text class="overview-widget__body mt-3">
            <div class="overview-widget__caption">
                <span class="text-body-medium" v-if="!placeholder">{{ caption }}</span>
                <v-skeleton-loader
                    class="skeleton-no-margin py-1"
                    width="200px"
                    type="text"
                    v-else-if="placeholder"
                ></v-skeleton-loader>
            </div>

            <div class="asset-summary-widget__metrics mt-5">
                <div
                    class="asset-summary-widget__metric"
                    :class="{ 'asset-summary-widget__metric--primary': item.color === 'primary' }"
                    :key="item.title"
                    v-for="item in items"
                >
                    <v-avatar rounded="lg" variant="tonal" :color="item.color" size="40">
                        <v-icon size="24" :icon="item.icon" />
                    </v-avatar>
                    <div class="d-flex flex-column gap-1 text-truncate">
                        <span class="overview-widget__caption text-body-medium">{{ item.title }}</span>
                        <span
                            class="overview-widget__amount text-title-large text-truncate"
                            :class="{ 'text-primary': item.color === 'primary' }"
                            v-if="!placeholder"
                            >{{ item.value }}</span
                        >
                        <v-skeleton-loader
                            class="skeleton-no-margin pb-2"
                            style="margin-top: 6px"
                            width="120px"
                            type="text"
                            :loading="true"
                            v-else-if="placeholder"
                        ></v-skeleton-loader>
                    </div>
                </div>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';
defineProps<{
    title: string;
    caption: string;
    icon: string;
    items: { title: string; value: string; color: string; icon: string }[];
    loading?: boolean;
    placeholder?: boolean;
}>();
</script>
