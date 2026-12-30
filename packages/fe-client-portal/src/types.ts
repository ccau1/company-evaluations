export interface PublicShareMetadata {
  token: string;
  label: string;
  organizationName: string;
  procurementTitle: string;
  procurementCode: string;
  allowDownload: boolean;
  includeCompanyScores: boolean;
  expiresAt?: string;
  expired: boolean;
  revoked: boolean;
  passwordRequired: boolean;
}

export interface SharedFile {
  id: string;
  fileName: string;
  mimeType: string;
  sizeBytes: number;
  category: string;
  uploadedBy: string;
  createdAt: string;
}

export interface StandardizedStatItem {
  label: string;
  stat: string;
}

export interface StandardizedEvaluationOutput {
  total_score: number;
  stats: StandardizedStatItem[];
  labels: string[];
  synopsis: string;
}

export interface SharedCompanySummary {
  id: string;
  name: string;
  website: string;
  sectorName: string;
  stage: string;
  eligibleForNextStep: boolean;
  score?: number;
  verdict?: string;
  standardizedOutput?: StandardizedEvaluationOutput;
}

export interface UnlockedShareRoom {
  metadata: PublicShareMetadata;
  clientName: string;
  status: string;
  budgetRangeUsd: string;
  targetCompletionDate: string;
  clientExpectations: string;
  files: SharedFile[];
  companies?: SharedCompanySummary[];
}

export interface SharePortalSSRState {
  url: string;
  token: string;
  theme?: "light" | "sand" | "nordic" | "dark" | "obsidian";
  metadata: PublicShareMetadata | null;
  unlocked: boolean;
  room: UnlockedShareRoom | null;
  notFound: boolean;
}
