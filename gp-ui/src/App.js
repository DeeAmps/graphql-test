import React from 'react';
import { ApolloClient, InMemoryCache, ApolloProvider, gql, useQuery } from '@apollo/client';
import './App.css';

const client = new ApolloClient({
  uri: 'http://localhost:8085/graphql',
  cache: new InMemoryCache(),
});

// GraphQL Query - Fetch only what we need!
const GET_ACCOUNT_DASHBOARD = gql`
  query GetAccountDashboard($userId: String!) {
    account(userId: $userId) {
      id
      mobile
      balance
      bonus
      points
      network
      hasKyc
      recentTransactions(limit: 5) {
        id
        type
        amount
        status
        createdAt
        description
      }
      activeJackpots {
        id
        name
        prize
        drawDate
        isActive
        ticketsCount
      }
      freebets {
        id
        amount
        expiresAt
        status
        description
      }
    }
  }
`;

function AccountDashboard() {
  const userId = 'user_123'; 

  const { loading, error, data } = useQuery(
GET_ACCOUNT_DASHBOARD,
    {
      variables: { userId },
      fetchPolicy: 'network-only', 
    }
  );

  if (loading) return <div className="loading">Loading account data...</div>;
  if (error) return <div className="error">Error: {error.message}</div>;

  const account = data?.account;

  return (
    <div className="app">
      

      <div className="dashboard">
        {/* Account Info Section */}
        <section className="card account-info">
          <h2>Account Information</h2>
          <div className="info-grid">
            <div className="info-item">
              <span className="label">Mobile:</span>
              <span className="value">{account?.mobile || 'N/A'}</span>
            </div>
            <div className="info-item highlight">
              <span className="label">Balance:</span>
              <span className="value">KES {account?.balance?.toLocaleString() || '0.00'}</span>
            </div>
            <div className="info-item highlight">
              <span className="label">Bonus:</span>
              <span className="value">KES {account?.bonus?.toLocaleString() || '0.00'}</span>
            </div>
            <div className="info-item">
              <span className="label">Points:</span>
              <span className="value">{account?.points?.toLocaleString() || '0'}</span>
            </div>
            <div className="info-item">
              <span className="label">Network:</span>
              <span className="value">{account?.network || 'N/A'}</span>
            </div>
            <div className="info-item">
              <span className="label">KYC Status:</span>
              <span className={`value ${account?.hasKyc ? 'verified' : 'unverified'}`}>
                {account?.hasKyc ? '✓ Verified' : '✗ Unverified'}
              </span>
            </div>
          </div>
        </section>

        {/* Recent Transactions */}
        {account?.recentTransactions && (
          <section className="card">
            <h2>Transactions</h2>
            <div className="transactions">
              {account.recentTransactions.map((txn) => (
                <div key={txn.id} className="transaction-item">
                  <div className="transaction-main">
                    <span className="transaction-type">{txn.type}</span>
                    <span className={`transaction-amount ${txn.amount >= 0 ? 'positive' : 'negative'}`}>
                      {txn.amount >= 0 ? '+' : ''}KES {Math.abs(txn.amount).toLocaleString()}
                    </span>
                  </div>
                  <div className="transaction-details">
                    <span className="transaction-desc">{txn.description}</span>
                    <span className={`transaction-status ${txn.status.toLowerCase()}`}>
                      {txn.status}
                    </span>
                  </div>
                  <div className="transaction-date">
                    {new Date(txn.createdAt).toLocaleString()}
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}

        {/* Active Jackpots */}
        {account?.activeJackpots && (
          <section className="card">
            <h2>Active Jackpots</h2>
            <div className="jackpots">
              {account.activeJackpots.map((jackpot) => (
                <div key={jackpot.id} className="jackpot-item">
                  <div className="jackpot-header">
                    <h3>{jackpot.name}</h3>
                    <span className="jackpot-prize">
                      KES {jackpot.prize.toLocaleString()}
                    </span>
                  </div>
                  <div className="jackpot-details">
                    <span>Draw: {new Date(jackpot.drawDate).toLocaleDateString()}</span>
                    <span className="tickets-badge">
                      {jackpot.ticketsCount} {jackpot.ticketsCount === 1 ? 'ticket' : 'tickets'}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}

        {/* Freebets */}
        {account?.freebets && (
          <section className="card">
            <h2>Freebets</h2>
            <div className="freebets">
              {account.freebets.map((freebet) => (
                <div key={freebet.id} className="freebet-item">
                  <div className="freebet-main">
                    <span className="freebet-amount">
                      KES {freebet.amount.toLocaleString()}
                    </span>
                    <span className={`freebet-status ${freebet.status.toLowerCase()}`}>
                      {freebet.status}
                    </span>
                  </div>
                  <div className="freebet-details">
                    <span>{freebet.description}</span>
                    <span className="freebet-expiry">
                      Expires: {new Date(freebet.expiresAt).toLocaleDateString()}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}

function App() {
  return (
    <ApolloProvider client={client}>
      <AccountDashboard />
    </ApolloProvider>
  );
}

export default App;
