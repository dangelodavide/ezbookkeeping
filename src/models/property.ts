import type { TransactionPictureInfoBasicResponse } from './transaction_picture_info.ts';

export interface PropertyRoom {
    readonly name: string;
    readonly area: number;
    readonly pictureIds: string[];
}

export interface PropertyTenant {
    id: string;
    name: string;
    phone: string;
    email: string;
    monthlyAmount: number;
    paymentDay: string;
    startDate: string;
    endDate: string;
    deposit: number;
    keys: string;
    declaredUse: string;
    note: string;
}

export interface PropertyPayment {
    id: string;
    month: string;
    tenantId: string;
    due: number;
    paid: number;
    paymentDate: string;
    method: string;
    note: string;
    transactionId?: string;
}

export interface PropertyLinkedTransaction {
    readonly id: string;
    readonly time: number;
    readonly utcOffset: number;
    readonly amount: number;
    readonly accountId: string;
    readonly accountName: string;
    readonly currency: string;
    readonly categoryId: string;
    readonly categoryName: string;
    readonly comment: string;
    readonly linkedPaid: number;
}

export interface PropertySaveRequest {
    readonly id: string;
    readonly type: number;
    readonly name: string;
    readonly address: string;
    readonly currency: string;
    readonly area: number;
    readonly purchasePrice: number;
    readonly currentValue: number;
    readonly monthlyRent: number;
    readonly purchaseTime: number;
    readonly comment: string;
    readonly rooms: PropertyRoom[];
    readonly furnished: boolean;
    readonly excludeFromGain: boolean;
    readonly tenants: PropertyTenant[];
    readonly payments: PropertyPayment[];
}

export interface PropertyDeleteRequest {
    readonly id: string;
}

export interface PropertyRoomResponse {
    readonly name: string;
    readonly area: number;
    readonly pictures: TransactionPictureInfoBasicResponse[];
}

export interface PropertyInfoResponse {
    readonly id: string;
    readonly type: number;
    readonly name: string;
    readonly address: string;
    readonly currency: string;
    readonly area: number;
    readonly purchasePrice: number;
    readonly currentValue: number;
    readonly monthlyRent: number;
    readonly purchaseTime: number;
    readonly comment: string;
    readonly rooms: PropertyRoomResponse[];
    readonly furnished: boolean;
    readonly excludeFromGain: boolean;
    readonly tenants: PropertyTenant[];
    readonly payments: PropertyPayment[];
    readonly linkedTransactions?: Record<string, PropertyLinkedTransaction>;
}

export const MAX_PICTURES_PER_PROPERTY_ROOM = 5;
