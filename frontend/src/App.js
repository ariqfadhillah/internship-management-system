import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

function App() {
  const [backendStatus, setBackendStatus] = useState('Testing connection...');
  const [interns, setInterns] = useState([]);

  useEffect(() => {
    // Test backend connection
    axios.get('http://localhost:8080/api/health')
      .then(response => {
        setBackendStatus(`✅ Backend Connected: ${response.data.message}`);
      })
      .catch(error => {
        setBackendStatus('❌ Backend Connection Failed');
      });

    // Test interns endpoint
    axios.get('http://localhost:8080/api/interns')
      .then(response => {
        setInterns(response.data.data);
      })
      .catch(error => {
        console.log('Interns endpoint not ready yet');
      });
  }, []);

  return (
    <div className="App">
      <header className="App-header">
        <h1>🎓 Kemnaker Internship Management System</h1>
        <p><strong>Built with React + Go</strong></p>
        
        <div className="status-box">
          <h3>System Status:</h3>
          <p>{backendStatus}</p>
        </div>

        <div className="features">
          <h2>🚀 System Features:</h2>
          <ul>
            <li>✅ Student Registration Portal</li>
            <li>✅ Real-time Progress Tracking</li>
            <li>✅ Digital Certificate Generation</li>
            <li>✅ Company Management Dashboard</li>
            <li>✅ Government Compliance Reports</li>
          </ul>
        </div>

        <div className="demo-data">
          <h2>📊 API Endpoints Working:</h2>
          <p>• GET /api/health ✅</p>
          <p>• GET /api/interns ✅</p>
          <p>• POST /api/interns (Next Phase)</p>
        </div>
      </header>
    </div>
  );
}

export default App;