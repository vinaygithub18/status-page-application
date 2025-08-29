'use client'

import { formatDistanceToNow } from 'date-fns'
import { CheckCircle, AlertTriangle, XCircle, Clock, AlertCircle } from 'lucide-react'

interface StatusPageProps {
  data: any
}

const getStatusIcon = (status: string) => {
  switch (status) {
    case 'operational':
      return <CheckCircle className="w-5 h-5 text-green-600" />
    case 'degraded_performance':
      return <AlertTriangle className="w-5 h-5 text-yellow-600" />
    case 'partial_outage':
      return <XCircle className="w-5 h-5 text-orange-600" />
    case 'major_outage':
      return <XCircle className="w-5 h-5 text-red-600" />
    default:
      return <Clock className="w-5 h-5 text-gray-600" />
  }
}

const getStatusColor = (status: string) => {
  switch (status) {
    case 'operational':
      return 'status-operational'
    case 'degraded_performance':
      return 'status-degraded_performance'
    case 'partial_outage':
      return 'status-partial_outage'
    case 'major_outage':
      return 'status-major_outage'
    default:
      return 'bg-gray-100 text-gray-800 border-gray-200'
  }
}

const getOverallStatusColor = (status: string) => {
  switch (status) {
    case 'operational':
      return 'bg-green-600'
    case 'degraded_performance':
      return 'bg-yellow-600'
    case 'partial_outage':
      return 'bg-orange-600'
    case 'major_outage':
      return 'bg-red-600'
    default:
      return 'bg-gray-600'
  }
}

export function StatusPage({ data }: StatusPageProps) {
  if (!data) {
    return (
      <div className="text-center py-12">
        <p className="text-gray-600">No status data available</p>
      </div>
    )
  }

  const { organization, services, incidents, overall_status, last_updated } = data

  return (
    <div className="space-y-8">
      {/* Header */}
      <div className="text-center">
        <h1 className="text-4xl font-bold text-gray-900 mb-2">{organization?.name || 'Status Page'}</h1>
        <p className="text-lg text-gray-600 mb-4">{organization?.description || 'Service status and incident updates'}</p>
        
        {/* Overall Status */}
        <div className="inline-flex items-center space-x-3 px-6 py-3 rounded-full bg-white shadow-sm border">
          <div className={`w-4 h-4 rounded-full ${getOverallStatusColor(overall_status)}`}></div>
          <span className="text-lg font-semibold capitalize">
            {overall_status.replace('_', ' ')}
          </span>
        </div>
        
        <p className="text-sm text-gray-500 mt-2">
          Last updated: {formatDistanceToNow(new Date(last_updated), { addSuffix: true })}
        </p>
      </div>

      {/* Services */}
      <div className="bg-white rounded-lg shadow-sm border">
        <div className="px-6 py-4 border-b">
          <h2 className="text-xl font-semibold text-gray-900">Services</h2>
        </div>
        <div className="divide-y">
          {services?.map((service: any) => (
            <div key={service.id} className="px-6 py-4">
              <div className="flex items-center justify-between">
                <div className="flex items-center space-x-3">
                  {getStatusIcon(service.status)}
                  <div>
                    <h3 className="font-medium text-gray-900">{service.name}</h3>
                    {service.description && (
                      <p className="text-sm text-gray-600">{service.description}</p>
                    )}
                  </div>
                </div>
                <div className="flex items-center space-x-4">
                  <span className={`px-3 py-1 rounded-full text-sm font-medium border ${getStatusColor(service.status)}`}>
                    {service.status.replace('_', ' ')}
                  </span>
                  <div className="text-right">
                    <div className="text-sm font-medium text-gray-900">{service.uptime}%</div>
                    <div className="text-xs text-gray-500">uptime</div>
                  </div>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Incidents */}
      {incidents && incidents.length > 0 && (
        <div className="bg-white rounded-lg shadow-sm border">
          <div className="px-6 py-4 border-b">
            <h2 className="text-xl font-semibold text-gray-900">Active Incidents</h2>
          </div>
          <div className="divide-y">
            {incidents.map((incident: any) => (
              <div key={incident.id} className="px-6 py-4">
                <div className="flex items-start space-x-3">
                  <AlertCircle className="w-5 h-5 text-red-600 mt-0.5" />
                  <div className="flex-1">
                    <div className="flex items-center justify-between">
                      <h3 className="font-medium text-gray-900">{incident.title}</h3>
                      <span className={`px-2 py-1 rounded-full text-xs font-medium ${getStatusColor(incident.status)}`}>
                        {incident.status.replace('_', ' ')}
                      </span>
                    </div>
                    {incident.description && (
                      <p className="text-sm text-gray-600 mt-1">{incident.description}</p>
                    )}
                    <div className="flex items-center space-x-4 mt-2 text-xs text-gray-500">
                      <span>Severity: {incident.severity}</span>
                      <span>Started: {formatDistanceToNow(new Date(incident.created_at), { addSuffix: true })}</span>
                      <span>Updated: {formatDistanceToNow(new Date(incident.updated_at), { addSuffix: true })}</span>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* No Active Incidents */}
      {(!incidents || incidents.length === 0) && (
        <div className="bg-white rounded-lg shadow-sm border p-8 text-center">
          <CheckCircle className="w-12 h-12 text-green-600 mx-auto mb-4" />
          <h3 className="text-lg font-medium text-gray-900 mb-2">All Systems Operational</h3>
          <p className="text-gray-600">No active incidents at this time.</p>
        </div>
      )}
    </div>
  )
}
