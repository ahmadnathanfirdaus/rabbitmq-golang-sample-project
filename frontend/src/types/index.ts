export interface ExportJob {
  id: string;
  status: 'PENDING' | 'PROCESSING' | 'COMPLETED' | 'FAILED';
  file_url: string | null;
  message: string | null;
  created_at: string;
  updated_at: string;
}

export interface JobsResponse {
  jobs: ExportJob[];
  count: number;
}

export interface StatsResponse {
  transactions: number;
  jobs: number;
}

export interface CreateJobResponse {
  message: string;
  job: ExportJob;
}
