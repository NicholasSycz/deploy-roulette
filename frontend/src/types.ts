export type Factor = {
    name: string;
    score: number;
    reason: string;
}

export type VerdictResponse = {
    score: number;
    verdict: string;
    reason: string;
    factors: Factor[];
}
