export enum RealEstateChartType {
    Pie = 0,
    Bar = 1,
    Column = 2,
    Area = 3
}

export const REAL_ESTATE_CHART_TYPE_NAMES: Record<RealEstateChartType, string> = {
    [RealEstateChartType.Pie]: 'Pie Chart',
    [RealEstateChartType.Bar]: 'Bar Chart',
    [RealEstateChartType.Column]: 'Column Chart',
    [RealEstateChartType.Area]: 'Area Chart'
};

export enum RealEstateSortingType {
    Amount = 0,
    Name = 2
}

export const REAL_ESTATE_SORTING_TYPE_NAMES: Record<RealEstateSortingType, string> = {
    [RealEstateSortingType.Amount]: 'Amount',
    [RealEstateSortingType.Name]: 'Name'
};

export interface RealEstateDataType {
    readonly type: number;
    readonly name: string;
    readonly chartTypes: RealEstateChartType[];
    readonly periodBased: boolean;
    readonly sortable: boolean;
}

export const REAL_ESTATE_DATA_TYPES: RealEstateDataType[] = [
    { type: 1, name: 'Current Value by Property Type', chartTypes: [RealEstateChartType.Pie, RealEstateChartType.Bar], periodBased: false, sortable: true },
    { type: 2, name: 'Current Value by Property', chartTypes: [RealEstateChartType.Pie, RealEstateChartType.Bar], periodBased: false, sortable: true },
    { type: 3, name: 'Purchase Price vs Current Value', chartTypes: [RealEstateChartType.Column], periodBased: false, sortable: true },
    { type: 4, name: 'Unrealized Gain by Property', chartTypes: [RealEstateChartType.Bar, RealEstateChartType.Column], periodBased: false, sortable: true },
    { type: 5, name: 'Rent Collected by Property', chartTypes: [RealEstateChartType.Pie, RealEstateChartType.Bar], periodBased: true, sortable: true },
    { type: 6, name: 'Rent To Be Collected by Property', chartTypes: [RealEstateChartType.Pie, RealEstateChartType.Bar], periodBased: true, sortable: true },
    { type: 7, name: 'Gross Yield by Property', chartTypes: [RealEstateChartType.Bar, RealEstateChartType.Column], periodBased: true, sortable: true },
    { type: 8, name: 'Monthly Rent Due vs Collected', chartTypes: [RealEstateChartType.Column, RealEstateChartType.Area], periodBased: true, sortable: false }
];

export const DEFAULT_REAL_ESTATE_DATA_TYPE: RealEstateDataType = REAL_ESTATE_DATA_TYPES[0]!;

export function getRealEstateDataType(type: number): RealEstateDataType {
    return REAL_ESTATE_DATA_TYPES.find(t => t.type === type) ?? DEFAULT_REAL_ESTATE_DATA_TYPE;
}
