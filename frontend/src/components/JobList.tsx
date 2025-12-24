import { ExportJob } from '../types';
import { getDownloadUrl } from '../api/jobs';

interface JobListProps {
  jobs: ExportJob[];
  loading: boolean;
}

export default function JobList({ jobs, loading }: JobListProps) {
  const getStatusClass = (status: string) => {
    switch (status) {
      case 'PENDING':
        return 'status-pending';
      case 'PROCESSING':
        return 'status-processing';
      case 'COMPLETED':
        return 'status-completed';
      case 'FAILED':
        return 'status-failed';
      default:
        return 'bg-gray-500';
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'PENDING':
        return '⏳';
      case 'PROCESSING':
        return '⚙️';
      case 'COMPLETED':
        return '✅';
      case 'FAILED':
        return '❌';
      default:
        return '❓';
    }
  };

  if (loading && jobs.length === 0) {
    return (
      <div className="flex justify-center items-center py-12">
        <div className="loader"></div>
        <span className="ml-3 text-gray-400">Loading jobs...</span>
      </div>
    );
  }

  if (jobs.length === 0) {
    return (
      <div className="text-center py-12">
        <div className="text-6xl mb-4">📄</div>
        <p className="text-gray-400 text-lg">No export jobs yet</p>
        <p className="text-gray-500 text-sm mt-2">
          Click "Generate Annual Report" to create your first PDF report
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {jobs.map((job) => (
        <div
          key={job.id}
          className="glass-card p-5 hover:border-indigo-500/30 transition-all duration-300"
        >
          <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div className="flex-1">
              <div className="flex items-center gap-3 mb-2">
                <span className="text-2xl">{getStatusIcon(job.status)}</span>
                <span
                  className={`px-3 py-1 rounded-full text-xs font-semibold ${getStatusClass(
                    job.status
                  )}`}
                >
                  {job.status}
                </span>
              </div>
              <p className="text-gray-300 text-sm font-mono truncate">
                ID: {job.id}
              </p>
              <p className="text-gray-500 text-xs mt-1">
                Created: {formatDate(job.created_at)}
              </p>
              {job.message && (
                <p className="text-red-400 text-xs mt-1">{job.message}</p>
              )}
            </div>

            <div className="flex items-center gap-3">
              {job.status === 'PROCESSING' && (
                <div className="flex items-center gap-2 text-blue-400">
                  <div className="loader"></div>
                  <span className="text-sm">Generating PDF...</span>
                </div>
              )}

              {job.status === 'COMPLETED' && job.file_url && (
                <a
                  href={getDownloadUrl(job.file_url)}
                  download
                  className="btn-download px-5 py-2.5 rounded-lg font-semibold text-white flex items-center gap-2"
                >
                  <svg
                    className="w-5 h-5"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
                    />
                  </svg>
                  Download PDF
                </a>
              )}
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
