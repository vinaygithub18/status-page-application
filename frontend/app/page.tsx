'use client'

import { useState, useEffect } from 'react'
import { StatusPage } from '@/components/StatusPage'
import { AdminPanel } from '@/components/AdminPanel'
import { useWebSocket } from '@/hooks/useWebSocket'

export default function Home() {
  const [isAdmin, setIsAdmin] = useState(false)
  const [organizationSlug, setOrganizationSlug] = useState('demo')
  const [statusData, setStatusData] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  const { lastMessage } = useWebSocket('ws://localhost:8080/ws')

  useEffect(() => {
    fetchStatusData()
  }, [organizationSlug])

  useEffect(() => {
    if (lastMessage) {
      const data = JSON.parse(lastMessage.data)
      if (data.type === 'service_status_updated' || data.type === 'incident_created') {
        fetchStatusData() // Refresh data on real-time updates
      }
    }
  }, [lastMessage])

  const fetchStatusData = async () => {
    try {
      setLoading(true)
      const response = await fetch(`/api/public/status/${organizationSlug}`)
      if (response.ok) {
        const data = await response.json()
        setStatusData(data)
      }
    } catch (error) {
      console.error('Failed to fetch status data:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600 mx-auto"></div>
          <p className="mt-4 text-gray-600">Loading status page...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center space-x-4">
              <h1 className="text-xl font-semibold text-gray-900">Status Page</h1>
              <div className="flex items-center space-x-2">
                <label htmlFor="org-slug" className="text-sm text-gray-600">Organization:</label>
                <input
                  id="org-slug"
                  type="text"
                  value={organizationSlug}
                  onChange={(e) => setOrganizationSlug(e.target.value)}
                  className="px-3 py-1 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Enter org slug"
                />
                <button
                  onClick={fetchStatusData}
                  className="px-3 py-1 bg-blue-600 text-white text-sm rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  Load
                </button>
              </div>
            </div>
            <button
              onClick={() => setIsAdmin(!isAdmin)}
              className="px-4 py-2 bg-gray-600 text-white text-sm rounded-md hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-gray-500"
            >
              {isAdmin ? 'View Status' : 'Admin Panel'}
            </button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {isAdmin ? (
          <AdminPanel organizationSlug={organizationSlug} onUpdate={fetchStatusData} />
        ) : (
          <StatusPage data={statusData} />
        )}
      </main>
    </div>
  )
}
