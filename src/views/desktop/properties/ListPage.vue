<template>
    <main-page-layout nav-items-class="account-category-tabs my-3">
        <template #nav-items>
            <div class="mx-2 mb-2">
                <span class="text-body-medium">{{ tt('Total real estate assets') }}</span>
                <div class="text-body-large text-primary text-truncate mt-1 mb-2">
                    <span v-if="!loading || properties.length > 0">{{ formatTotal(sumByType(ALL_TYPES, p => p.currentValue)) }}</span>
                    <v-skeleton-loader class="skeleton-no-margin mt-1 mb-2" type="text" :loading="true" v-else></v-skeleton-loader>
                </div>
                <span class="text-body-medium">{{ tt('Real estate income') }} {{ currentYear }}</span>
                <div class="text-body-large text-income text-truncate mt-1 mb-2">
                    <span>{{ formatTotal(sumByType(ALL_TYPES, p => getIncomeOfYear(p, currentYear))) }}</span>
                </div>
                <span class="text-body-medium">{{ tt('Gross annual yield') }}</span>
                <div class="text-body-large mt-1">
                    <span>{{ formatYield(totalYield) }}</span>
                </div>
            </div>

            <v-divider class="my-2" />

            <li class="nav-link" :key="pType.type" v-for="pType in allPropertyTypes">
                <a class="d-flex align-center cursor-pointer"
                   :class="{ 'router-link-active router-link-exact-active': activeType === pType.type, 'disabled': loading }"
                   @click="activeType = pType.type">
                    <v-icon class="me-3" size="24" :icon="pType.icon" />
                    <div class="nav-item-title d-flex flex-column text-truncate">
                        <small class="text-truncate text-start smaller">{{ formatTotal(sumByType(pType.type, p => p.currentValue)) }}</small>
                        <span class="text-body-medium text-truncate text-start">{{ tt(pType.name) }}</span>
                    </div>
                </a>
            </li>
        </template>

        <template #content>
            <v-card min-height="780">
                <template #title>
                    <div class="title-and-toolbar d-flex align-center">
                        <span>{{ tt('Real Estate List') }}</span>
                        <v-btn class="ms-3" color="default" variant="outlined"
                               :disabled="loading" @click="openEdit()">{{ tt('Add') }}</v-btn>
                        <v-btn density="compact" color="default" variant="text" class="ms-2"
                               :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload(true)">
                            <template #loader>
                                <v-progress-circular indeterminate size="20"/>
                            </template>
                            <v-icon :icon="mdiRefresh" size="24" />
                            <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                        </v-btn>
                    </div>
                </template>

                <v-card-text class="accounts-overview-title text-truncate pt-0">
                    <div class="d-flex align-center">
                        <span class="accounts-overview-subtitle">{{ tt('Current Value') }}</span>
                        <span class="accounts-overview-amount ms-3">{{ formatTotal(sumByType(activeType, p => p.currentValue)) }}</span>
                    </div>
                </v-card-text>

                <v-row class="ps-4 pe-2 pe-md-4" v-if="!loading && activeProperties.length < 1">
                    <v-col cols="12">
                        <span class="text-body-medium">{{ tt('No available property') }}</span>
                    </v-col>
                </v-row>

                <v-row class="ps-4 pe-4">
                    <v-col cols="12">
                        <v-card border class="card-title-with-bg account-card mb-4 h-auto"
                                :key="property.id" v-for="property in activeProperties">
                            <template #title>
                                <div class="account-title d-flex align-center">
                                    <v-icon size="1.5rem" :icon="getTypeIcon(property.type)" />
                                    <span class="account-name text-truncate ms-2">{{ property.name }}</span>
                                    <small class="account-currency text-truncate ms-2 align-self-end">{{ property.address }}</small>
                                    <v-chip class="ms-2" size="x-small" variant="tonal" v-if="property.furnished">{{ tt('Furnished') }}</v-chip>
                                    <v-chip class="ms-2" size="x-small" variant="tonal" v-if="property.excludeFromGain">{{ tt('Excluded from unrealized gain') }}</v-chip>
                                    <v-spacer/>
                                    <v-chip class="ms-2" size="small" variant="tonal" color="success"
                                            :key="tenant.id" v-for="tenant in getCurrentTenants(property)">{{ tenant.name }}</v-chip>
                                    <v-chip size="small" variant="tonal" v-if="!getCurrentTenants(property).length">{{ tt('Vacant') }}</v-chip>
                                </div>
                            </template>
                            <v-divider/>
                            <v-card-text>
                                <div class="d-flex flex-wrap ga-6 mb-3 text-body-medium">
                                    <div><span class="text-medium-emphasis">{{ tt('Area') }}:</span> {{ formatArea(property.area) }}</div>
                                    <div><span class="text-medium-emphasis">{{ tt('Purchase Price') }}:</span> {{ formatAmount(property.purchasePrice, property.currency) }}</div>
                                    <div v-if="property.purchaseTime"><span class="text-medium-emphasis">{{ tt('Purchase Date') }}:</span> {{ formatDate(property.purchaseTime) }}</div>
                                    <div><span class="text-medium-emphasis">{{ tt('Monthly Rent') }}:</span> {{ property.monthlyRent ? formatAmount(property.monthlyRent, property.currency) : '—' }}</div>
                                    <div><span class="text-medium-emphasis">{{ tt('Collected') }} {{ currentYear }}:</span> <span class="text-income">{{ formatAmount(getIncomeOfYear(property, currentYear), property.currency) }}</span></div>
                                    <div><span class="text-medium-emphasis">{{ tt('Yield (last 12 months)') }}:</span> {{ formatYield(getYield(property)) }}</div>
                                    <div v-if="getOutstanding(property) > 0"><span class="text-medium-emphasis">{{ tt('To be collected') }}:</span> <span class="text-expense">{{ formatAmount(getOutstanding(property), property.currency) }}</span></div>
                                </div>
                                <div class="d-flex flex-wrap ga-2 mb-2" v-if="property.rooms.some(r => r.pictures.length)">
                                    <template :key="idx" v-for="(room, idx) in property.rooms">
                                        <a :key="pic.pictureId" v-for="pic in room.pictures" :href="getPictureUrl(pic.originalUrl)" target="_blank" :title="room.name">
                                            <v-img class="property-thumb" cover :src="getPictureUrl(pic.originalUrl)" />
                                        </a>
                                    </template>
                                </div>
                                <div class="d-flex account-toolbar align-center">
                                    <v-btn class="px-2" density="comfortable" color="default" variant="text"
                                           :disabled="loading" :prepend-icon="mdiCashMultiple" @click="openEdit(property, 'payments')">{{ tt('Payments') }}</v-btn>
                                    <v-btn class="px-2 ms-1" density="comfortable" color="default" variant="text"
                                           :disabled="loading" :prepend-icon="mdiAccountMultipleOutline" @click="openEdit(property, 'tenants')">{{ tt('Tenants') }}</v-btn>
                                    <v-btn class="px-2 ms-1" density="comfortable" color="default" variant="text"
                                           :disabled="loading" :prepend-icon="mdiPencilOutline" @click="openEdit(property)">{{ tt('Edit') }}</v-btn>
                                    <v-btn class="px-2 ms-1" density="comfortable" color="default" variant="text"
                                           :disabled="loading" :prepend-icon="mdiDeleteOutline" @click="remove(property)">{{ tt('Delete') }}</v-btn>
                                    <v-spacer/>
                                    <span class="account-balance ms-2">{{ formatAmount(property.currentValue, property.currency) }}</span>
                                </div>
                            </v-card-text>
                        </v-card>
                    </v-col>
                </v-row>
            </v-card>
        </template>
    </main-page-layout>

    <v-dialog width="1200" :persistent="true" v-model="showEditDialog">
        <v-card class="pa-2 pa-sm-4 pa-md-4">
            <template #title>
                <div class="d-flex align-center">
                    <h4 class="text-h4">{{ editing.id ? editing.name : tt('Add Property') }}</h4>
                </div>
            </template>
            <v-tabs class="mx-4" v-model="editTab">
                <v-tab value="info">{{ tt('Details') }}</v-tab>
                <v-tab value="tenants">{{ tt('Tenants') }}</v-tab>
                <v-tab value="payments">{{ tt('Payments') }}</v-tab>
                <v-tab value="photos">{{ tt('Photos') }}</v-tab>
            </v-tabs>
            <v-card-text class="property-dialog-body">
                <v-window class="disable-tab-transition" v-model="editTab">
                    <v-window-item value="info">
                        <v-row class="mt-1">
                            <v-col cols="12" md="6">
                                <v-text-field :label="tt('Name')" :disabled="submitting" v-model="editing.name" />
                            </v-col>
                            <v-col cols="12" md="3">
                                <v-select :label="tt('Type')" :disabled="submitting" item-title="label" item-value="type"
                                          :items="propertyTypeOptions" v-model="editing.type" />
                            </v-col>
                            <v-col cols="12" md="3">
                                <v-switch color="primary" :label="tt('Furnished')" :disabled="submitting" v-model="editing.furnished" />
                            </v-col>
                            <v-col cols="12" md="6">
                                <v-switch color="primary" :label="tt('Exclude from unrealized gain')" :disabled="submitting" v-model="editing.excludeFromGain" />
                            </v-col>
                            <v-col cols="12" md="8">
                                <v-text-field :label="tt('Address')" :disabled="submitting" v-model="editing.address" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <currency-select :label="tt('Currency')" :disabled="submitting" v-model="editing.currency" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <amount-input :label="tt('Purchase Price')" :currency="editing.currency" :show-currency="true"
                                              :persistent-placeholder="true" :disabled="submitting" v-model="editing.purchasePrice" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <amount-input :label="tt('Current Value')" :currency="editing.currency" :show-currency="true"
                                              :persistent-placeholder="true" :disabled="submitting" v-model="editing.currentValue" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <amount-input :label="tt('Monthly Rent')" :currency="editing.currency" :show-currency="true"
                                              :persistent-placeholder="true" :disabled="submitting" v-model="editing.monthlyRent" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <v-text-field type="number" min="0" step="0.01" suffix="m²" :label="tt('Area')"
                                              :disabled="submitting" v-model.number="editing.areaSqm" />
                            </v-col>
                            <v-col cols="12" md="4">
                                <v-text-field type="date" :label="tt('Purchase Date')" :disabled="submitting" v-model="editing.purchaseDate" />
                            </v-col>
                            <v-col cols="12">
                                <v-textarea rows="2" :label="tt('Description')" :disabled="submitting" v-model="editing.comment" />
                            </v-col>
                        </v-row>
                    </v-window-item>

                    <v-window-item value="tenants">
                        <div class="d-flex align-center mt-2 mb-3">
                            <v-btn size="small" variant="outlined" :disabled="submitting" @click="addTenant">{{ tt('Add Tenant') }}</v-btn>
                        </div>
                        <span class="text-body-medium" v-if="!editing.tenants.length">{{ tt('No tenant') }}</span>
                        <v-card border class="mb-3 pa-3" :key="tenant.id" v-for="tenant in sortedTenants">
                            <div class="d-flex align-center mb-2">
                                <v-chip size="small" variant="tonal" :color="isTenantActive(tenant) ? 'success' : 'default'">
                                    {{ isTenantActive(tenant) ? tt('Current tenant') : tt('Former tenant') }}
                                </v-chip>
                                <v-spacer/>
                                <v-btn variant="text" size="small" :icon="mdiDeleteOutline" :disabled="submitting" @click="removeTenant(tenant)" />
                            </div>
                            <v-row dense>
                                <v-col cols="12" md="4"><v-text-field density="compact" :label="tt('Full Name')" v-model="tenant.name" /></v-col>
                                <v-col cols="12" md="4"><v-text-field density="compact" :label="tt('Phone')" v-model="tenant.phone" /></v-col>
                                <v-col cols="12" md="4"><v-text-field density="compact" :label="tt('Email')" v-model="tenant.email" /></v-col>
                                <v-col cols="12" md="3">
                                    <amount-input density="compact" :label="tt('Monthly Amount')" :currency="editing.currency" :show-currency="true"
                                                  :persistent-placeholder="true" v-model="tenant.monthlyAmount" />
                                </v-col>
                                <v-col cols="12" md="3"><v-text-field density="compact" :label="tt('Payment Day')" v-model="tenant.paymentDay" /></v-col>
                                <v-col cols="12" md="3"><v-text-field density="compact" type="date" :label="tt('Usage Start Date')" v-model="tenant.startDate" /></v-col>
                                <v-col cols="12" md="3"><v-text-field density="compact" type="date" :label="tt('Expected End Date')" v-model="tenant.endDate" /></v-col>
                                <v-col cols="12" md="3">
                                    <amount-input density="compact" :label="tt('Deposit Received')" :currency="editing.currency" :show-currency="true"
                                                  :persistent-placeholder="true" v-model="tenant.deposit" />
                                </v-col>
                                <v-col cols="12" md="5"><v-text-field density="compact" :label="tt('Keys / Remotes Handed Over')" v-model="tenant.keys" /></v-col>
                                <v-col cols="12" md="4"><v-text-field density="compact" :label="tt('Declared Use')" v-model="tenant.declaredUse" /></v-col>
                                <v-col cols="12"><v-text-field density="compact" :label="tt('Note')" v-model="tenant.note" /></v-col>
                            </v-row>
                        </v-card>
                    </v-window-item>

                    <v-window-item value="payments">
                        <div class="d-flex align-center flex-wrap ga-3 mt-2 mb-3">
                            <v-select density="compact" max-width="140" hide-details :label="tt('Year')" :items="paymentYears" v-model="paymentYear" />
                            <v-btn size="small" variant="outlined" :disabled="submitting" @click="addPayment">{{ tt('Add Month') }}</v-btn>
                            <v-spacer/>
                            <span class="text-body-medium">{{ tt('Total due') }}: <b>{{ formatAmount(yearTotals.due, editing.currency) }}</b></span>
                            <span class="text-body-medium">{{ tt('Total paid') }}: <b class="text-income">{{ formatAmount(yearTotals.paid, editing.currency) }}</b></span>
                            <span class="text-body-medium">{{ tt('Remaining balance') }}: <b :class="yearTotals.due - yearTotals.paid > 0 ? 'text-expense' : ''">{{ formatAmount(yearTotals.due - yearTotals.paid, editing.currency) }}</b></span>
                        </div>
                        <v-table density="compact" class="property-payments-table">
                            <thead>
                            <tr>
                                <th>{{ tt('Month') }}</th>
                                <th>{{ tt('Tenant') }}</th>
                                <th>{{ tt('Due') }}</th>
                                <th>{{ tt('Paid') }}</th>
                                <th>{{ tt('Payment Date') }}</th>
                                <th>{{ tt('Method') }}</th>
                                <th>{{ tt('Transaction') }}</th>
                                <th>{{ tt('Status') }}</th>
                                <th>{{ tt('Note') }}</th>
                                <th></th>
                            </tr>
                            </thead>
                            <tbody>
                            <tr v-if="!yearPayments.length">
                                <td colspan="10" class="text-medium-emphasis">{{ tt('No payment recorded') }}</td>
                            </tr>
                            <tr :key="payment.id" v-for="payment in yearPayments">
                                <td style="min-width: 150px"><v-text-field density="compact" variant="plain" hide-details type="month" v-model="payment.month" /></td>
                                <td style="min-width: 160px"><v-select density="compact" variant="plain" hide-details item-title="name" item-value="id" :items="editing.tenants" v-model="payment.tenantId" /></td>
                                <td style="min-width: 120px"><amount-input density="compact" variant="plain" :currency="editing.currency" v-model="payment.due" /></td>
                                <td style="min-width: 120px"><amount-input density="compact" variant="plain" :currency="editing.currency" v-model="payment.paid" /></td>
                                <td style="min-width: 150px"><v-text-field density="compact" variant="plain" hide-details type="date" v-model="payment.paymentDate" /></td>
                                <td style="min-width: 130px"><v-select density="compact" variant="plain" hide-details item-title="label" item-value="value" :items="paymentMethods" v-model="payment.method" /></td>
                                <td style="min-width: 170px">
                                    <div class="d-flex align-center" v-if="payment.transactionId">
                                        <v-chip size="small" variant="tonal" :color="linkedTransactions[payment.transactionId] ? 'success' : 'error'"
                                                :prepend-icon="mdiLinkVariant" @click="openLinkDialog(payment)">
                                            <span v-if="linkedTransactions[payment.transactionId]">{{ getLinkedTransactionLabel(linkedTransactions[payment.transactionId]!) }}</span>
                                            <span v-else>{{ tt('Transaction not found') }}</span>
                                        </v-chip>
                                        <v-btn variant="text" size="x-small" :icon="mdiLinkVariantOff" :title="tt('Unlink transaction')" @click="payment.transactionId = ''" />
                                    </div>
                                    <v-btn size="small" variant="text" color="warning" :prepend-icon="mdiLinkVariantPlus"
                                           :disabled="submitting" @click="openLinkDialog(payment)" v-else>{{ tt('Link Transaction') }}</v-btn>
                                </td>
                                <td><v-chip size="small" variant="tonal" :color="getPaymentStatus(payment).color">{{ tt(getPaymentStatus(payment).name) }}</v-chip></td>
                                <td style="min-width: 200px"><v-text-field density="compact" variant="plain" hide-details v-model="payment.note" /></td>
                                <td><v-btn variant="text" size="small" :icon="mdiDeleteOutline" @click="removePayment(payment)" /></td>
                            </tr>
                            </tbody>
                        </v-table>
                    </v-window-item>

                    <v-window-item value="photos">
                        <div class="d-flex align-center mt-2 mb-3">
                            <v-btn size="small" variant="outlined" :disabled="submitting"
                                   @click="editing.rooms.push({ name: '', areaSqm: 0, pictures: [] })">{{ tt('Add Room') }}</v-btn>
                            <span class="text-body-small text-medium-emphasis ms-3">{{ tt('Use rooms also for keys or condition photos') }}</span>
                        </div>
                        <v-card border class="mb-3 pa-3" :key="idx" v-for="(room, idx) in editing.rooms">
                            <v-row dense>
                                <v-col cols="12" md="6">
                                    <v-text-field density="compact" :label="tt('Room Name')" :disabled="submitting" v-model="room.name" />
                                </v-col>
                                <v-col cols="9" md="4">
                                    <v-text-field density="compact" type="number" min="0" step="0.01" suffix="m²" :label="tt('Area')"
                                                  :disabled="submitting" v-model.number="room.areaSqm" />
                                </v-col>
                                <v-col cols="3" md="2" class="d-flex justify-end">
                                    <v-btn variant="text" :icon="mdiDeleteOutline" :disabled="submitting" @click="editing.rooms.splice(idx, 1)" />
                                </v-col>
                            </v-row>
                            <div class="d-flex flex-wrap ga-2 align-center">
                                <div class="property-thumb-wrapper" :key="pic.pictureId" v-for="(pic, pIdx) in room.pictures">
                                    <a :href="getPictureUrl(pic.originalUrl)" target="_blank"><v-img class="property-thumb" cover :src="getPictureUrl(pic.originalUrl)" /></a>
                                    <v-btn class="property-thumb-remove" size="x-small" color="error" :icon="mdiClose"
                                           :disabled="submitting" @click="room.pictures.splice(pIdx, 1)" />
                                </div>
                                <v-btn variant="tonal" :prepend-icon="mdiImagePlusOutline"
                                       :disabled="submitting || uploading || room.pictures.length >= MAX_PICTURES_PER_PROPERTY_ROOM"
                                       :loading="uploading && uploadingRoom === room" @click="pickPicture(room)">
                                    {{ tt('Add Photo') }} ({{ room.pictures.length }}/{{ MAX_PICTURES_PER_PROPERTY_ROOM }})
                                </v-btn>
                            </div>
                        </v-card>
                    </v-window-item>
                </v-window>
            </v-card-text>
            <v-card-text>
                <div class="w-100 d-flex justify-center flex-wrap mt-sm-1 mt-md-2 gap-4">
                    <v-btn :disabled="submitting || uploading || !editing.name" :loading="submitting" @click="save">{{ tt('Save') }}</v-btn>
                    <v-btn color="secondary" variant="tonal" :disabled="submitting" @click="showEditDialog = false">{{ tt('Cancel') }}</v-btn>
                </div>
            </v-card-text>
        </v-card>
    </v-dialog>

    <v-dialog width="1000" v-model="showLinkDialog">
        <v-card class="pa-2 pa-sm-4">
            <template #title>
                <h4 class="text-h4">{{ tt('Link Payment to Transaction') }}</h4>
            </template>
            <v-card-text v-if="linkingPayment">
                <div class="text-body-medium mb-3">
                    {{ linkingPayment.month }} · {{ getTenantName(linkingPayment.tenantId) }} ·
                    {{ tt('Paid') }} <b>{{ formatAmount(linkingPayment.paid, editing.currency) }}</b>
                </div>
                <div class="d-flex align-center flex-wrap ga-3 mb-2">
                    <v-text-field density="compact" max-width="180" hide-details type="date" :label="tt('From')" v-model="candidateFrom" />
                    <v-text-field density="compact" max-width="180" hide-details type="date" :label="tt('To')" v-model="candidateTo" />
                    <v-btn size="small" variant="outlined" :loading="loadingCandidates" @click="loadCandidates">{{ tt('Search Transactions') }}</v-btn>
                    <v-spacer />
                    <v-checkbox density="compact" hide-details :label="tt('Only rent income')" v-model="onlyRentCandidates" />
                </div>
                <v-table density="compact" class="property-candidates-table" height="300" fixed-header>
                    <thead>
                    <tr>
                        <th>{{ tt('Date') }}</th>
                        <th>{{ tt('Account') }}</th>
                        <th>{{ tt('Category') }}</th>
                        <th class="text-right">{{ tt('Amount') }}</th>
                        <th class="text-right">{{ tt('Available') }}</th>
                        <th>{{ tt('Description') }}</th>
                        <th></th>
                    </tr>
                    </thead>
                    <tbody>
                    <tr v-if="!visibleCandidates.length">
                        <td colspan="7" class="text-medium-emphasis">{{ loadingCandidates ? tt('Loading...') : tt('No income transaction in this period') }}</td>
                    </tr>
                    <tr :key="candidate.id" :class="{ 'property-candidate-selected': candidate.id === linkingPayment.transactionId }"
                        v-for="candidate in visibleCandidates">
                        <td class="text-no-wrap">{{ formatDate(candidate.time) }}</td>
                        <td class="text-no-wrap">{{ candidate.accountName }}</td>
                        <td class="text-no-wrap">{{ candidate.categoryName }}</td>
                        <td class="text-right text-no-wrap">{{ formatAmount(candidate.amount, candidate.currency || editing.currency) }}</td>
                        <td class="text-right text-no-wrap" :class="getAvailableAmount(candidate) < linkingPayment.paid ? 'text-expense' : 'text-income'">
                            {{ formatAmount(getAvailableAmount(candidate), candidate.currency || editing.currency) }}
                        </td>
                        <td class="property-candidate-comment" :title="candidate.comment">{{ candidate.comment }}</td>
                        <td>
                            <v-btn size="small" variant="tonal" :disabled="getAvailableAmount(candidate) <= 0 && candidate.id !== linkingPayment.transactionId"
                                   @click="linkTransaction(candidate)">{{ tt('Link Transaction') }}</v-btn>
                        </td>
                    </tr>
                    </tbody>
                </v-table>

                <v-divider class="my-4" />
                <div class="text-subtitle-1 mb-2">{{ tt('Or create a new income transaction') }}</div>
                <v-row dense>
                    <v-col cols="12" md="3">
                        <v-select density="compact" item-title="name" item-value="id" :label="tt('Account')" :items="incomeAccounts" v-model="newTransaction.accountId" />
                    </v-col>
                    <v-col cols="12" md="3">
                        <v-select density="compact" item-title="name" item-value="id" :label="tt('Category')" :items="incomeCategories" v-model="newTransaction.categoryId" />
                    </v-col>
                    <v-col cols="6" md="2">
                        <v-text-field density="compact" type="date" :label="tt('Date')" v-model="newTransaction.date" />
                    </v-col>
                    <v-col cols="6" md="2">
                        <amount-input density="compact" :currency="editing.currency" :label="tt('Amount')" v-model="newTransaction.amount" />
                    </v-col>
                    <v-col cols="12" md="2" class="d-flex align-start">
                        <v-btn block :loading="creatingTransaction"
                               :disabled="!newTransaction.accountId || !newTransaction.categoryId || !newTransaction.date || newTransaction.amount <= 0"
                               @click="createAndLinkTransaction">{{ tt('Create and Link') }}</v-btn>
                    </v-col>
                    <v-col cols="12">
                        <v-text-field density="compact" :label="tt('Description')" v-model="newTransaction.comment" />
                    </v-col>
                </v-row>
            </v-card-text>
            <v-card-actions class="justify-center">
                <v-btn color="secondary" variant="tonal" @click="showLinkDialog = false">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>

    <input ref="pictureInput" type="file" accept="image/*" style="display: none" @change="uploadPicture" />
    <confirm-dialog ref="confirmDialog"/>
    <snack-bar ref="snackbar" />
</template>

<script setup lang="ts">
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import SnackBar from '@/components/desktop/SnackBar.vue';

import { ref, computed, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import type { TransactionPictureInfoBasicResponse } from '@/models/transaction_picture_info.ts';
import {
    type PropertyInfoResponse,
    type PropertyTenant,
    type PropertyPayment,
    type PropertyLinkedTransaction,
    MAX_PICTURES_PER_PROPERTY_ROOM
} from '@/models/property.ts';

import { KnownFileType } from '@/core/file.ts';
import { ImageUploadQualityType } from '@/core/image.ts';

import { CategoryType } from '@/core/category.ts';
import { TransactionType } from '@/core/transaction.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { getBrowserTimezoneOffsetMinutes } from '@/lib/datetime.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import services from '@/lib/services.ts';

import {
    mdiRefresh,
    mdiPencilOutline,
    mdiDeleteOutline,
    mdiClose,
    mdiImagePlusOutline,
    mdiHomeCityOutline,
    mdiHomeOutline,
    mdiStorefrontOutline,
    mdiGarage,
    mdiOfficeBuildingOutline,
    mdiCashMultiple,
    mdiAccountMultipleOutline,
    mdiLinkVariant,
    mdiLinkVariantOff,
    mdiLinkVariantPlus
} from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type SnackBarType = InstanceType<typeof SnackBar>;

interface EditingRoom {
    name: string;
    areaSqm: number;
    pictures: TransactionPictureInfoBasicResponse[];
}

interface EditingProperty {
    id: string;
    type: number;
    name: string;
    address: string;
    currency: string;
    areaSqm: number;
    purchasePrice: number;
    currentValue: number;
    monthlyRent: number;
    purchaseDate: string;
    comment: string;
    furnished: boolean;
    excludeFromGain: boolean;
    rooms: EditingRoom[];
    tenants: PropertyTenant[];
    payments: PropertyPayment[];
}

const ALL_TYPES = 0;

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatNumberToLocalizedNumerals } = useI18n();
const userStore = useUserStore();
const exchangeRatesStore = useExchangeRatesStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const snackbar = useTemplateRef<SnackBarType>('snackbar');
const pictureInput = useTemplateRef<HTMLInputElement>('pictureInput');

const today = new Date();
const currentYear = today.getFullYear().toString();
const todayText = toDateText(today);
const last12Months = Array.from({ length: 12 }, (_, i) => toDateText(new Date(today.getFullYear(), today.getMonth() - i, 1)).substring(0, 7));

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const uploading = ref<boolean>(false);
const uploadingRoom = ref<EditingRoom | null>(null);
const properties = ref<PropertyInfoResponse[]>([]);
const activeType = ref<number>(ALL_TYPES);
const showEditDialog = ref<boolean>(false);
const editTab = ref<string>('info');
const editing = ref<EditingProperty>(newEditingProperty());
const paymentYear = ref<string>(currentYear);
const linkedTransactions = ref<Record<string, PropertyLinkedTransaction>>({});
const showLinkDialog = ref<boolean>(false);
const linkingPayment = ref<PropertyPayment | null>(null);
const candidateFrom = ref<string>('');
const candidateTo = ref<string>('');
const candidates = ref<PropertyLinkedTransaction[]>([]);
const loadingCandidates = ref<boolean>(false);
const onlyRentCandidates = ref<boolean>(false);
const creatingTransaction = ref<boolean>(false);
const newTransaction = ref({ accountId: '', categoryId: '', date: '', amount: 0, comment: '' });

const allPropertyTypes = [
    { type: ALL_TYPES, name: 'All Properties', icon: mdiHomeCityOutline },
    { type: 1, name: 'Apartments', icon: mdiHomeOutline },
    { type: 2, name: 'Commercial Units', icon: mdiStorefrontOutline },
    { type: 3, name: 'Garages', icon: mdiGarage },
    { type: 4, name: 'Other Properties', icon: mdiOfficeBuildingOutline }
];

const paymentMethods = computed(() => [
    { value: 'cash', label: tt('Cash') },
    { value: 'transfer', label: tt('Bank Transfer') },
    { value: 'other', label: tt('Other') }
]);

const propertyTypeOptions = computed(() => allPropertyTypes.filter(t => t.type !== ALL_TYPES).map(t => ({ type: t.type, label: tt(t.name) })));
const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
const activeProperties = computed<PropertyInfoResponse[]>(() => properties.value.filter(p => activeType.value === ALL_TYPES || p.type === activeType.value));

const totalYield = computed<number | null>(() => {
    const income = sumByType(ALL_TYPES, p => getIncomeOfLast12Months(p));
    const cost = sumByType(ALL_TYPES, p => p.purchasePrice);

    if (!income || !cost || cost.toSafeIntegerNumber() <= 0) {
        return null;
    }

    return income.toSafeIntegerNumber() / cost.toSafeIntegerNumber() * 100;
});

const incomeAccounts = computed(() => accountsStore.allVisiblePlainAccounts
    .filter(a => a.currency === editing.value.currency)
    .map(a => ({ id: a.id, name: a.name, category: a.category })));

const incomeCategories = computed(() => {
    const result: { id: string, name: string }[] = [];

    for (const category of transactionCategoriesStore.allTransactionCategories[CategoryType.Income] ?? []) {
        for (const sub of category.subCategories ?? []) {
            if (sub.visible) {
                result.push({ id: sub.id, name: `${sub.name} (${category.name})` });
            }
        }
    }

    return result;
});

const rentCategoryId = computed<string>(() => {
    const usedCategoryIds = Object.values(linkedTransactions.value).map(t => t.categoryId);
    const used = incomeCategories.value.find(c => usedCategoryIds.includes(c.id));
    const byName = incomeCategories.value.find(c => /affitt|rent|locaz/i.test(c.name));
    return used?.id ?? byName?.id ?? '';
});

const visibleCandidates = computed<PropertyLinkedTransaction[]>(() => {
    const selectedId = linkingPayment.value?.transactionId;
    const list = candidates.value.filter(c => !onlyRentCandidates.value || c.categoryId === rentCategoryId.value || c.id === selectedId);

    if (selectedId && linkedTransactions.value[selectedId] && !list.some(c => c.id === selectedId)) {
        list.unshift(linkedTransactions.value[selectedId]!);
    }

    return list;
});

const sortedTenants = computed<PropertyTenant[]>(() => [...editing.value.tenants].sort((a, b) => (b.startDate || '').localeCompare(a.startDate || '')));

const paymentYears = computed<string[]>(() => {
    const years = new Set<string>([currentYear, paymentYear.value]);
    editing.value.payments.forEach(p => years.add(p.month.substring(0, 4)));
    return [...years].sort().reverse();
});

const yearPayments = computed<PropertyPayment[]>(() => editing.value.payments
    .filter(p => p.month.startsWith(paymentYear.value))
    .sort((a, b) => a.month.localeCompare(b.month)));

const yearTotals = computed(() => ({
    due: yearPayments.value.reduce((sum, p) => sum + (p.due || 0), 0),
    paid: yearPayments.value.reduce((sum, p) => sum + (p.paid || 0), 0)
}));

function newEditingProperty(): EditingProperty {
    return {
        id: '', type: 1, name: '', address: '', currency: userStore.currentUserDefaultCurrency, areaSqm: 0,
        purchasePrice: 0, currentValue: 0, monthlyRent: 0, purchaseDate: '', comment: '', furnished: false, excludeFromGain: false,
        rooms: [], tenants: [], payments: []
    };
}

function toDateText(date: Date): string {
    return `${date.getFullYear()}-${(date.getMonth() + 1).toString().padStart(2, '0')}-${date.getDate().toString().padStart(2, '0')}`;
}

function generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substring(2, 8);
}

function getTypeIcon(type: number): string {
    return allPropertyTypes.find(t => t.type === type)?.icon ?? mdiHomeCityOutline;
}

function isTenantActive(tenant: PropertyTenant): boolean {
    return (!tenant.startDate || tenant.startDate <= todayText) && (!tenant.endDate || tenant.endDate >= todayText);
}

function getCurrentTenants(property: PropertyInfoResponse): PropertyTenant[] {
    return property.tenants.filter(t => isTenantActive(t));
}

function getIncomeOfYear(property: PropertyInfoResponse, year: string): number {
    return property.payments.filter(p => p.month.startsWith(year)).reduce((sum, p) => sum + (p.paid || 0), 0);
}

function getIncomeOfLast12Months(property: PropertyInfoResponse): number {
    return property.payments.filter(p => last12Months.includes(p.month)).reduce((sum, p) => sum + (p.paid || 0), 0);
}

function getOutstanding(property: PropertyInfoResponse): number {
    return property.payments.reduce((sum, p) => sum + Math.max((p.due || 0) - (p.paid || 0), 0), 0);
}

function getYield(property: PropertyInfoResponse): number | null {
    return property.purchasePrice > 0 ? getIncomeOfLast12Months(property) / property.purchasePrice * 100 : null;
}

function getPaymentStatus(payment: PropertyPayment): { name: string, color: string } {
    if (payment.due > 0 && payment.paid >= payment.due) {
        return { name: 'Paid', color: 'success' };
    } else if (payment.paid > 0) {
        return { name: 'Partially paid', color: 'warning' };
    } else if (payment.due > 0) {
        return { name: 'To be paid', color: 'error' };
    }

    return { name: 'Nothing due', color: 'default' };
}

function sumByType(type: number, getValue: (p: PropertyInfoResponse) => number): BigDecimal | null {
    let total = parseBigDecimal(0);

    for (const p of properties.value) {
        if (type !== ALL_TYPES && p.type !== type) {
            continue;
        }

        const value = parseBigDecimal(getValue(p));

        if (p.currency === defaultCurrency.value) {
            total = total.add(value);
        } else {
            const exchanged = exchangeRatesStore.getExchangedAmount(value, p.currency, defaultCurrency.value);

            if (!exchanged) {
                return null;
            }

            total = total.add(exchanged.truncate());
        }
    }

    return total;
}

function formatTotal(value: BigDecimal | null): string {
    return value ? formatAmountToLocalizedNumeralsWithCurrency(value, defaultCurrency.value) : '—';
}

function formatAmount(value: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(value), currency);
}

function formatYield(value: number | null): string {
    return value === null ? '— %' : `${formatNumberToLocalizedNumerals(value, 2)} %`;
}

function formatArea(area: number): string {
    return area ? `${formatNumberToLocalizedNumerals(area / 100, 2)} m²` : '—';
}

function formatDate(unixTime: number): string {
    return new Date(unixTime * 1000).toLocaleDateString();
}

function getPictureUrl(originalUrl: string): string {
    // the server already appends a derived picture token to the url
    return originalUrl;
}

function showError(error: unknown): void {
    const err = error as { response?: { data?: unknown }, processed?: boolean };

    if (!err.processed) {
        snackbar.value?.showError((err.response?.data ?? error) as never);
    }
}

function reload(force?: boolean): void {
    loading.value = true;

    services.getAllProperties().then(response => {
        properties.value = response.data?.result ?? [];
        loading.value = false;

        if (force) {
            snackbar.value?.showMessage('Real estate list has been updated');
        }
    }).catch(error => {
        loading.value = false;
        showError(error);
    });
}

function openEdit(property?: PropertyInfoResponse, tab?: string): void {
    if (!property) {
        editing.value = newEditingProperty();
    } else {
        editing.value = {
            id: property.id,
            type: property.type,
            name: property.name,
            address: property.address,
            currency: property.currency,
            areaSqm: property.area / 100,
            purchasePrice: property.purchasePrice,
            currentValue: property.currentValue,
            monthlyRent: property.monthlyRent,
            purchaseDate: property.purchaseTime ? toDateText(new Date(property.purchaseTime * 1000)) : '',
            comment: property.comment,
            furnished: property.furnished,
            excludeFromGain: !!property.excludeFromGain,
            rooms: property.rooms.map(r => ({ name: r.name, areaSqm: r.area / 100, pictures: [...r.pictures] })),
            tenants: property.tenants.map(t => ({ ...t })),
            payments: property.payments.map(p => ({ ...p }))
        };
    }

    linkedTransactions.value = { ...(property?.linkedTransactions ?? {}) };

    paymentYear.value = currentYear;
    editTab.value = tab ?? 'info';
    showEditDialog.value = true;
}

function addTenant(): void {
    editing.value.tenants.push({
        id: generateId(), name: '', phone: '', email: '', monthlyAmount: editing.value.monthlyRent, paymentDay: '',
        startDate: todayText, endDate: '', deposit: 0, keys: '', declaredUse: '', note: ''
    });
}

function removeTenant(tenant: PropertyTenant): void {
    editing.value.tenants = editing.value.tenants.filter(t => t !== tenant);
}

function addPayment(): void {
    const months = yearPayments.value.map(p => p.month);
    let month = months.length ? months[months.length - 1]! : `${paymentYear.value}-${(today.getMonth() + 1).toString().padStart(2, '0')}`;

    if (months.length) {
        const [y, m] = month.split('-').map(Number);
        month = toDateText(new Date(y!, m!, 1)).substring(0, 7);
    }

    const tenant = editing.value.tenants.find(t => isTenantActive(t));

    editing.value.payments.push({
        id: generateId(), month, tenantId: tenant?.id ?? '', due: tenant?.monthlyAmount ?? 0, paid: 0,
        paymentDate: '', method: 'transfer', note: ''
    });

    paymentYear.value = month.substring(0, 4);
}

function getTenantName(tenantId: string): string {
    return editing.value.tenants.find(t => t.id === tenantId)?.name ?? '—';
}

function getLinkedTransactionLabel(transaction: PropertyLinkedTransaction): string {
    return `${formatDate(transaction.time)} · ${formatAmount(transaction.amount, transaction.currency || editing.value.currency)} · ${transaction.accountName}`;
}

// Amount of the transaction not yet covered by other rent payments (saved in other properties or edited here)
function getAvailableAmount(transaction: PropertyLinkedTransaction): number {
    const editingLinked = editing.value.payments
        .filter(p => p !== linkingPayment.value && p.transactionId === transaction.id)
        .reduce((sum, p) => sum + (p.paid || 0), 0);
    const savedElsewhere = editing.value.id ? transaction.linkedPaid - getSavedPaidOfEditingProperty(transaction.id) : transaction.linkedPaid;
    return transaction.amount - savedElsewhere - editingLinked;
}

function getSavedPaidOfEditingProperty(transactionId: string): number {
    const saved = properties.value.find(p => p.id === editing.value.id);
    return (saved?.payments ?? []).filter(p => p.transactionId === transactionId).reduce((sum, p) => sum + (p.paid || 0), 0);
}

function shiftDate(dateText: string, days: number): string {
    const [y, m, d] = dateText.split('-').map(Number);
    return toDateText(new Date(y!, m! - 1, d! + days));
}

function toUnixTime(dateText: string, endOfDay: boolean): number {
    const [y, m, d] = dateText.split('-').map(Number);
    const date = endOfDay ? new Date(y!, m! - 1, d!, 23, 59, 59) : new Date(y!, m! - 1, d!, 0, 0, 0);
    return Math.floor(date.getTime() / 1000);
}

function openLinkDialog(payment: PropertyPayment): void {
    linkingPayment.value = payment;

    const linked = payment.transactionId ? linkedTransactions.value[payment.transactionId] : undefined;
    const center = linked ? toDateText(new Date(linked.time * 1000)) : (payment.paymentDate || `${payment.month}-01`);
    candidateFrom.value = shiftDate(center, -31);
    candidateTo.value = shiftDate(center, 31);
    candidates.value = [];

    const tenant = getTenantName(payment.tenantId);
    const preferredAccount = incomeAccounts.value.find(a => payment.method === 'cash' ? a.category === 1 : a.category !== 1);
    newTransaction.value = {
        accountId: preferredAccount?.id ?? incomeAccounts.value[0]?.id ?? '',
        categoryId: rentCategoryId.value,
        date: payment.paymentDate || todayText,
        amount: payment.paid,
        comment: `Incasso affitto | ${editing.value.name} | ${tenant} | competenza ${payment.month}`
    };

    showLinkDialog.value = true;
    accountsStore.loadAllAccounts({ force: false }).catch(error => showError(error));
    transactionCategoriesStore.loadAllCategories({ force: false }).then(() => {
        if (!newTransaction.value.categoryId) {
            newTransaction.value.categoryId = rentCategoryId.value;
        }
    }).catch(error => showError(error));
    loadCandidates();
}

function loadCandidates(): void {
    if (!candidateFrom.value || !candidateTo.value) {
        return;
    }

    loadingCandidates.value = true;

    services.getPropertyTransactionCandidates({
        propertyId: editing.value.id,
        minTime: toUnixTime(candidateFrom.value, false),
        maxTime: toUnixTime(candidateTo.value, true)
    }).then(response => {
        loadingCandidates.value = false;
        candidates.value = (response.data?.result ?? []).map(c => ({ ...c, linkedPaid: c.linkedPaid + getSavedPaidOfEditingProperty(c.id) }));
    }).catch(error => {
        loadingCandidates.value = false;
        showError(error);
    });
}

function linkTransaction(transaction: PropertyLinkedTransaction): void {
    const payment = linkingPayment.value;

    if (!payment) {
        return;
    }

    linkedTransactions.value[transaction.id] = transaction;
    payment.transactionId = transaction.id;

    if (!payment.paid) {
        payment.paid = Math.max(Math.min(payment.due || transaction.amount, getAvailableAmount(transaction)), 0);
    }

    if (!payment.paymentDate) {
        payment.paymentDate = toDateText(new Date(transaction.time * 1000));
    }

    showLinkDialog.value = false;
}

function createAndLinkTransaction(): void {
    const req = newTransaction.value;
    const time = toUnixTime(req.date, false) + 12 * 3600;
    creatingTransaction.value = true;

    services.addTransaction({
        type: TransactionType.Income,
        categoryId: req.categoryId,
        time: time,
        utcOffset: getBrowserTimezoneOffsetMinutes(time),
        sourceAccountId: req.accountId,
        destinationAccountId: '0',
        sourceAmount: req.amount,
        destinationAmount: 0,
        hideAmount: false,
        tagIds: [],
        pictureIds: [],
        comment: req.comment,
        clientSessionId: generateRandomUUID()
    }).then(response => {
        creatingTransaction.value = false;
        const created = response.data?.result;

        if (!created) {
            return;
        }

        const account = incomeAccounts.value.find(a => a.id === req.accountId);
        const category = incomeCategories.value.find(c => c.id === req.categoryId);

        linkTransaction({
            id: created.id,
            time: created.time,
            utcOffset: created.utcOffset,
            amount: created.sourceAmount,
            accountId: req.accountId,
            accountName: account?.name ?? '',
            currency: editing.value.currency,
            categoryId: req.categoryId,
            categoryName: category?.name ?? '',
            comment: req.comment,
            linkedPaid: 0
        });
        snackbar.value?.showMessage('Transaction created and linked. Remember to save the property.');
    }).catch(error => {
        creatingTransaction.value = false;
        showError(error);
    });
}

function removePayment(payment: PropertyPayment): void {
    editing.value.payments = editing.value.payments.filter(p => p !== payment);
}

function pickPicture(room: EditingRoom): void {
    uploadingRoom.value = room;
    pictureInput.value?.click();
}

function uploadPicture(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    const room = uploadingRoom.value;
    input.value = '';

    if (!file || !room) {
        return;
    }

    uploading.value = true;

    // The server only accepts jpg/png/gif/webp, so re-encode every photo (e.g. iPhone HEIC) to JPEG in the browser first
    compressJpgImageByQuality(file, ImageUploadQualityType.QHD2K).catch(() => {
        throw new Error('Unable to read this image. Please use a JPG, PNG or WebP photo.');
    }).then(blob => {
        return services.uploadTransactionPicture({ pictureFile: KnownFileType.JPG.createFileFromBlob(blob, 'image') });
    }).then(response => {
        uploading.value = false;

        if (response.data?.result) {
            room.pictures.push(response.data.result);
        }
    }).catch(error => {
        uploading.value = false;
        showError(error);
    });
}

function save(): void {
    const e = editing.value;
    submitting.value = true;

    services.saveProperty({
        id: e.id || '0',
        type: e.type,
        name: e.name,
        address: e.address,
        currency: e.currency,
        area: Math.round((e.areaSqm || 0) * 100),
        purchasePrice: e.purchasePrice,
        currentValue: e.currentValue,
        monthlyRent: e.monthlyRent,
        purchaseTime: e.purchaseDate ? Math.floor(new Date(e.purchaseDate).getTime() / 1000) : 0,
        comment: e.comment,
        furnished: e.furnished,
        excludeFromGain: e.excludeFromGain,
        rooms: e.rooms.filter(r => r.name).map(r => ({
            name: r.name,
            area: Math.round((r.areaSqm || 0) * 100),
            pictureIds: r.pictures.map(p => p.pictureId)
        })),
        tenants: e.tenants.filter(t => t.name.trim()),
        payments: e.payments.filter(p => /^\d{4}-\d{2}$/.test(p.month))
    }).then(() => {
        submitting.value = false;
        showEditDialog.value = false;
        reload();
    }).catch(error => {
        submitting.value = false;
        showError(error);
    });
}

function remove(property: PropertyInfoResponse): void {
    confirmDialog.value?.open('Are you sure you want to delete this property?').then(() => {
        loading.value = true;

        services.deleteProperty({ id: property.id }).then(() => {
            reload();
        }).catch(error => {
            loading.value = false;
            showError(error);
        });
    });
}

reload();
</script>

<style>
.account-category-tabs .nav-link {
    height: calc(var(--v-tabs-height) * 1.5);
}

.accounts-overview-title {
    line-height: 2rem !important;
    min-height: 52px;
    display: flex;
    align-items: flex-end;
}

.accounts-overview-amount {
    font-size: 1.5rem;
    color: rgba(var(--v-theme-on-background), var(--v-high-emphasis-opacity));
}

.accounts-overview-subtitle {
    font-size: 1rem;
    line-height: 1.75rem;
}

.account-card .account-title {
    font-size: 1rem;
    line-height: 1.5rem !important;
}

.account-card .account-currency {
    font-size: 0.8rem;
    color: rgba(var(--v-theme-on-background), var(--v-medium-emphasis-opacity));
}

.account-card .account-balance {
    font-size: 1rem;
    color: rgba(var(--v-theme-on-background), var(--v-high-emphasis-opacity));
}

.property-dialog-body {
    min-height: 480px;
}

.property-payments-table td {
    padding: 0 6px !important;
}

.property-candidates-table td {
    padding: 0 6px !important;
}

.property-candidate-comment {
    max-width: 260px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.property-candidate-selected {
    background-color: rgba(var(--v-theme-success), 0.12);
}

.property-thumb {
    width: 96px;
    height: 72px;
    border-radius: 6px;
}

.property-thumb-wrapper {
    position: relative;
}

.property-thumb-remove {
    position: absolute;
    top: -6px;
    right: -6px;
}
</style>
