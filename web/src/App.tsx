import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider, useAuth } from './hooks/useAuth'
import Layout from './components/Layout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import MapPage from './pages/MapPage'
import Devices from './pages/Devices'
import DeviceDetail from './pages/DeviceDetail'
import IngestionDiagnostics from './pages/IngestionDiagnostics'
import Vehicles from './pages/Vehicles'
import AssetDetail from './pages/AssetDetail'
import Fleets from './pages/Fleets'
import Organizations from './pages/Organizations'
import Accounts from './pages/Accounts'
import Roles from './pages/Roles'
import Alerts from './pages/Alerts'
import AlertRules from './pages/AlertRules'
import Geofences from './pages/Geofences'
import UnknownDevices from './pages/UnknownDevices'
import TrackHistory from './pages/TrackHistory'
import MapSettings from './pages/MapSettings'
import SystemSettings from './pages/SystemSettings'
import Notifications from './pages/Notifications'
import Drivers from './pages/Drivers'
import AuditLogs from './pages/AuditLogs'
import Reports from './pages/Reports'
import Commands from './pages/Commands'
import DemoScenarios from './pages/DemoScenarios'
import './App.css'

const queryClient = new QueryClient()

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function GuestRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (isAuthenticated) return <Navigate to="/" replace />
  return <>{children}</>
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <BrowserRouter>
          <Routes>
            <Route path="/login" element={<GuestRoute><Login /></GuestRoute>} />
            <Route element={<ProtectedRoute><Layout /></ProtectedRoute>}>
              <Route path="/" element={<Dashboard />} />
              <Route path="/map" element={<MapPage />} />
              <Route path="/devices" element={<Devices />} />
              <Route path="/devices/:id" element={<DeviceDetail />} />
              <Route path="/ingestion-diagnostics" element={<IngestionDiagnostics />} />
              <Route path="/vehicles" element={<Vehicles />} />
              <Route path="/drivers" element={<Drivers />} />
              <Route path="/assets/:id" element={<AssetDetail />} />
              <Route path="/fleets" element={<Fleets />} />
              <Route path="/organizations" element={<Organizations />} />
              <Route path="/accounts" element={<Accounts />} />
              <Route path="/roles" element={<Roles />} />
              <Route path="/alerts" element={<Alerts />} />
              <Route path="/alert-rules" element={<AlertRules />} />
              <Route path="/geofences" element={<Geofences />} />
              <Route path="/unknown-devices" element={<UnknownDevices />} />
              <Route path="/tracks" element={<TrackHistory />} />
              <Route path="/map-settings" element={<MapSettings />} />
              <Route path="/system-settings" element={<SystemSettings />} />
              <Route path="/notifications" element={<Notifications />} />
              <Route path="/audit-logs" element={<AuditLogs />} />
              <Route path="/reports" element={<Reports />} />
              <Route path="/commands" element={<Commands />} />
              <Route path="/demo-scenarios" element={<DemoScenarios />} />
            </Route>
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  )
}
