import { JobsResponse, CreateJobResponse, StatsResponse } from '../types';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export async function getJobs(): Promise<JobsResponse> {
  const response = await fetch(`${API_URL}/api/jobs`);
  if (!response.ok) {
    throw new Error('Failed to fetch jobs');
  }
  return response.json();
}

export async function createJob(): Promise<CreateJobResponse> {
  const response = await fetch(`${API_URL}/api/jobs`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
  });
  if (!response.ok) {
    throw new Error('Failed to create job');
  }
  return response.json();
}

export async function getStats(): Promise<StatsResponse> {
  const response = await fetch(`${API_URL}/api/stats`);
  if (!response.ok) {
    throw new Error('Failed to fetch stats');
  }
  return response.json();
}

export function getDownloadUrl(fileUrl: string): string {
  return `${API_URL}${fileUrl}`;
}
