import { ref, computed, watch, type Ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';

import type { PropertyInfoResponse, PropertyTenant } from '@/models/property.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import services from '@/lib/services.ts';

// Shared across all real estate widgets so a dashboard refresh triggers a single request
const properties = ref<PropertyInfoResponse[]>([]);
const loaded = ref<boolean>(false);
const fetching = ref<boolean>(false);
let inFlight: Promise<void> | null = null;

function fetchProperties(): Promise<void> {
    if (inFlight) {
        return inFlight;
    }

    fetching.value = true;
    inFlight = services.getAllProperties().then(response => {
        properties.value = response.data?.result ?? [];
        loaded.value = true;
    }).catch(() => {
        // keep previous data, widgets show what they have
    }).finally(() => {
        fetching.value = false;
        inFlight = null;
    });

    return inFlight;
}

function toMonthText(date: Date): string {
    return `${date.getFullYear()}-${(date.getMonth() + 1).toString().padStart(2, '0')}`;
}

export function useRealEstateOverviewData(dashboardLoading: Ref<boolean | undefined>) {
    const { formatAmountToLocalizedNumeralsWithCurrency, formatNumberToLocalizedNumerals } = useI18n();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();

    const today = new Date();
    const todayText = `${toMonthText(today)}-${today.getDate().toString().padStart(2, '0')}`;
    const currentMonth = toMonthText(today);
    const last12Months: string[] = Array.from({ length: 12 }, (_, i) => toMonthText(new Date(today.getFullYear(), today.getMonth() - 11 + i, 1)));

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
    const placeholder = computed<boolean>(() => !loaded.value && (fetching.value || !!dashboardLoading.value));

    function convert(amount: number, currency: string): number {
        if (!amount || currency === defaultCurrency.value) {
            return amount || 0;
        }

        const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(amount), currency, defaultCurrency.value);
        return exchanged ? exchanged.truncate().toSafeIntegerNumber() : 0;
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
        if (value === null || !Number.isFinite(value)) {
            return '— %';
        }

        return `${signed && value > 0 ? '+' : ''}${formatNumberToLocalizedNumerals(value, 2)} %`;
    }

    function isTenantActive(tenant: PropertyTenant): boolean {
        return (!tenant.startDate || tenant.startDate <= todayText) && (!tenant.endDate || tenant.endDate >= todayText);
    }

    function getMonthAmounts(property: PropertyInfoResponse, month: string): { due: number, paid: number } {
        let due = 0;
        let paid = 0;

        for (const payment of property.payments) {
            if (payment.month === month) {
                due += convert(payment.due || 0, property.currency);
                paid += convert(payment.paid || 0, property.currency);
            }
        }

        return { due, paid };
    }

    watch(dashboardLoading, (value, oldValue) => {
        if (value && !oldValue) {
            fetchProperties();
        }
    });

    if (!loaded.value || !!dashboardLoading.value) {
        fetchProperties();
    }

    return {
        properties,
        placeholder,
        currentMonth,
        last12Months,
        defaultCurrency,
        convert,
        formatMoney,
        formatCompact,
        formatPercent,
        isTenantActive,
        getMonthAmounts
    };
}
