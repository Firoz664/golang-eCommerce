#!/usr/bin/env python3
"""
Performance Test Results Analyzer for Golang E-commerce API
Analyzes k6 CSV output files and generates detailed performance reports
"""

import os
import sys
import pandas as pd
import numpy as np
import glob
import json
from datetime import datetime, timedelta
import argparse
import matplotlib.pyplot as plt
import seaborn as sns
from pathlib import Path

class PerformanceAnalyzer:
    def __init__(self, results_dir):
        self.results_dir = Path(results_dir)
        self.csv_files = list(self.results_dir.glob("*.csv"))
        self.analysis_results = {}
        
    def load_data(self, csv_file):
        """Load and preprocess k6 CSV data"""
        try:
            df = pd.read_csv(csv_file)
            
            # Convert timestamp to datetime if present
            if 'timestamp' in df.columns:
                df['timestamp'] = pd.to_datetime(df['timestamp'])
            
            # Ensure numeric columns are properly typed
            numeric_columns = ['http_req_duration', 'http_req_blocked', 'http_req_connecting', 
                             'http_req_receiving', 'http_req_sending', 'http_req_waiting']
            
            for col in numeric_columns:
                if col in df.columns:
                    df[col] = pd.to_numeric(df[col], errors='coerce')
            
            return df
            
        except Exception as e:
            print(f"Error loading {csv_file}: {e}")
            return None
    
    def analyze_response_times(self, df, test_name):
        """Analyze response time metrics"""
        if 'http_req_duration' not in df.columns:
            return None
            
        duration_col = df['http_req_duration']
        
        analysis = {
            'count': len(duration_col),
            'mean': duration_col.mean(),
            'median': duration_col.median(),
            'std': duration_col.std(),
            'min': duration_col.min(),
            'max': duration_col.max(),
            'p50': duration_col.quantile(0.50),
            'p75': duration_col.quantile(0.75),
            'p90': duration_col.quantile(0.90),
            'p95': duration_col.quantile(0.95),
            'p99': duration_col.quantile(0.99),
            'p99_9': duration_col.quantile(0.999)
        }
        
        # Performance classification
        analysis['classification'] = self.classify_performance(analysis['p95'])
        
        return analysis
    
    def analyze_error_rates(self, df, test_name):
        """Analyze error rates and status codes"""
        analysis = {
            'total_requests': len(df),
            'error_rate': 0,
            'status_codes': {},
            'error_classification': 'Good'
        }
        
        if 'http_req_failed' in df.columns:
            failed_requests = df['http_req_failed'].sum()
            analysis['error_rate'] = (failed_requests / len(df)) * 100
            analysis['failed_requests'] = failed_requests
            analysis['successful_requests'] = len(df) - failed_requests
        
        if 'status' in df.columns:
            analysis['status_codes'] = df['status'].value_counts().to_dict()
        
        # Error rate classification
        if analysis['error_rate'] > 10:
            analysis['error_classification'] = 'Poor'
        elif analysis['error_rate'] > 5:
            analysis['error_classification'] = 'Fair'
        elif analysis['error_rate'] > 1:
            analysis['error_classification'] = 'Good'
        else:
            analysis['error_classification'] = 'Excellent'
            
        return analysis
    
    def analyze_throughput(self, df, test_name):
        """Analyze throughput and request rates"""
        analysis = {
            'total_requests': len(df),
            'throughput_rps': 0,
            'peak_rps': 0,
            'throughput_classification': 'Unknown'
        }
        
        if 'timestamp' in df.columns and len(df) > 1:
            # Calculate test duration
            duration_seconds = (df['timestamp'].max() - df['timestamp'].min()).total_seconds()
            
            if duration_seconds > 0:
                analysis['test_duration_seconds'] = duration_seconds
                analysis['throughput_rps'] = len(df) / duration_seconds
                
                # Calculate peak RPS (using 1-second windows)
                df_resampled = df.set_index('timestamp').resample('1S').size()
                analysis['peak_rps'] = df_resampled.max() if len(df_resampled) > 0 else 0
        
        # Throughput classification
        rps = analysis['throughput_rps']
        if rps > 100:
            analysis['throughput_classification'] = 'Excellent'
        elif rps > 50:
            analysis['throughput_classification'] = 'Good'
        elif rps > 20:
            analysis['throughput_classification'] = 'Fair'
        else:
            analysis['throughput_classification'] = 'Poor'
            
        return analysis
    
    def classify_performance(self, p95_response_time):
        """Classify performance based on 95th percentile response time"""
        if p95_response_time < 500:
            return 'Excellent'
        elif p95_response_time < 1000:
            return 'Good'
        elif p95_response_time < 2000:
            return 'Fair'
        elif p95_response_time < 5000:
            return 'Poor'
        else:
            return 'Critical'
    
    def analyze_file(self, csv_file):
        """Analyze a single CSV file"""
        test_name = csv_file.stem
        print(f"Analyzing {test_name}...")
        
        df = self.load_data(csv_file)
        if df is None or len(df) == 0:
            return None
            
        analysis = {
            'test_name': test_name,
            'file_path': str(csv_file),
            'response_times': self.analyze_response_times(df, test_name),
            'error_rates': self.analyze_error_rates(df, test_name),
            'throughput': self.analyze_throughput(df, test_name),
            'raw_data_summary': {
                'total_rows': len(df),
                'columns': list(df.columns),
                'date_range': {
                    'start': df['timestamp'].min().isoformat() if 'timestamp' in df.columns else None,
                    'end': df['timestamp'].max().isoformat() if 'timestamp' in df.columns else None
                }
            }
        }
        
        return analysis
    
    def generate_summary_report(self):
        """Generate a comprehensive summary report"""
        print("\n" + "="*80)
        print("PERFORMANCE TEST ANALYSIS SUMMARY")
        print("="*80)
        
        print(f"Results Directory: {self.results_dir}")
        print(f"Analysis Date: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        print(f"Total Test Files: {len(self.csv_files)}")
        print()
        
        if not self.analysis_results:
            print("No analysis results available.")
            return
            
        # Overall summary table
        print("OVERALL PERFORMANCE SUMMARY")
        print("-" * 40)
        
        summary_data = []
        for test_name, analysis in self.analysis_results.items():
            if analysis and analysis['response_times']:
                rt = analysis['response_times']
                er = analysis['error_rates']
                tp = analysis['throughput']
                
                summary_data.append({
                    'Test': test_name,
                    'Requests': er['total_requests'],
                    'Avg RT (ms)': f"{rt['mean']:.0f}",
                    'P95 RT (ms)': f"{rt['p95']:.0f}",
                    'Error Rate (%)': f"{er['error_rate']:.1f}",
                    'RPS': f"{tp['throughput_rps']:.1f}",
                    'Classification': rt['classification']
                })
        
        if summary_data:
            df_summary = pd.DataFrame(summary_data)
            print(df_summary.to_string(index=False))
        
        print("\n" + "="*80)
        
        # Detailed analysis for each test
        for test_name, analysis in self.analysis_results.items():
            if not analysis:
                continue
                
            print(f"\nDETAILED ANALYSIS: {test_name.upper()}")
            print("-" * 50)
            
            # Response Time Analysis
            if analysis['response_times']:
                rt = analysis['response_times']
                print(f"Response Times:")
                print(f"  Mean: {rt['mean']:.2f} ms")
                print(f"  Median: {rt['median']:.2f} ms")
                print(f"  P95: {rt['p95']:.2f} ms")
                print(f"  P99: {rt['p99']:.2f} ms")
                print(f"  Max: {rt['max']:.2f} ms")
                print(f"  Classification: {rt['classification']}")
                
                # Performance recommendations
                if rt['p95'] > 2000:
                    print(f"  ⚠️  WARNING: P95 response time exceeds 2 seconds")
                if rt['p99'] > 5000:
                    print(f"  🚨 CRITICAL: P99 response time exceeds 5 seconds")
                
            # Error Rate Analysis
            if analysis['error_rates']:
                er = analysis['error_rates']
                print(f"\nError Analysis:")
                print(f"  Total Requests: {er['total_requests']:,}")
                print(f"  Error Rate: {er['error_rate']:.2f}%")
                print(f"  Classification: {er['error_classification']}")
                
                if er['error_rate'] > 5:
                    print(f"  ⚠️  WARNING: Error rate exceeds 5%")
                    
                if 'status_codes' in er and er['status_codes']:
                    print(f"  Status Codes: {er['status_codes']}")
            
            # Throughput Analysis  
            if analysis['throughput']:
                tp = analysis['throughput']
                print(f"\nThroughput Analysis:")
                print(f"  Average RPS: {tp['throughput_rps']:.2f}")
                print(f"  Peak RPS: {tp['peak_rps']:.2f}")
                print(f"  Classification: {tp['throughput_classification']}")
                
                if tp['throughput_rps'] < 30:
                    print(f"  ⚠️  WARNING: Throughput below target of 30 RPS")
    
    def generate_json_report(self):
        """Generate JSON report for programmatic analysis"""
        report = {
            'metadata': {
                'analysis_date': datetime.now().isoformat(),
                'results_directory': str(self.results_dir),
                'total_files_analyzed': len(self.analysis_results)
            },
            'summary': {},
            'detailed_results': self.analysis_results
        }
        
        # Calculate overall summary metrics
        if self.analysis_results:
            all_response_times = []
            all_error_rates = []
            all_throughputs = []
            
            for analysis in self.analysis_results.values():
                if analysis and analysis['response_times']:
                    all_response_times.append(analysis['response_times']['p95'])
                if analysis and analysis['error_rates']:
                    all_error_rates.append(analysis['error_rates']['error_rate'])
                if analysis and analysis['throughput']:
                    all_throughputs.append(analysis['throughput']['throughput_rps'])
            
            report['summary'] = {
                'avg_p95_response_time': np.mean(all_response_times) if all_response_times else 0,
                'max_p95_response_time': np.max(all_response_times) if all_response_times else 0,
                'avg_error_rate': np.mean(all_error_rates) if all_error_rates else 0,
                'max_error_rate': np.max(all_error_rates) if all_error_rates else 0,
                'avg_throughput': np.mean(all_throughputs) if all_throughputs else 0,
                'total_throughput': np.sum(all_throughputs) if all_throughputs else 0
            }
        
        # Save JSON report
        json_file = self.results_dir / 'analysis_report.json'
        with open(json_file, 'w') as f:
            json.dump(report, f, indent=2, default=str)
        
        print(f"\nJSON report saved: {json_file}")
        return report
    
    def run_analysis(self):
        """Run complete analysis on all CSV files"""
        if not self.csv_files:
            print(f"No CSV files found in {self.results_dir}")
            return
            
        print(f"Found {len(self.csv_files)} CSV files to analyze")
        
        for csv_file in self.csv_files:
            analysis = self.analyze_file(csv_file)
            if analysis:
                self.analysis_results[analysis['test_name']] = analysis
        
        self.generate_summary_report()
        self.generate_json_report()
        
        print(f"\nAnalysis complete! Results saved in {self.results_dir}")

def main():
    parser = argparse.ArgumentParser(description='Analyze k6 performance test results')
    parser.add_argument('results_dir', nargs='?', help='Directory containing CSV result files')
    parser.add_argument('--format', choices=['console', 'json', 'both'], default='both',
                       help='Output format (default: both)')
    parser.add_argument('--latest', action='store_true',
                       help='Analyze the most recent results directory')
    
    args = parser.parse_args()
    
    # Determine results directory
    if args.latest:
        results_dirs = glob.glob("results/*")
        if results_dirs:
            results_dir = max(results_dirs, key=os.path.getctime)
        else:
            print("No results directories found")
            sys.exit(1)
    elif args.results_dir:
        results_dir = args.results_dir
    else:
        # Try to find the most recent results directory
        results_dirs = glob.glob("results/*")
        if results_dirs:
            results_dir = max(results_dirs, key=os.path.getctime)
            print(f"Using most recent results directory: {results_dir}")
        else:
            print("No results directory specified and none found")
            print("Usage: python3 analyze-performance.py <results_directory>")
            sys.exit(1)
    
    if not os.path.exists(results_dir):
        print(f"Results directory not found: {results_dir}")
        sys.exit(1)
    
    # Run analysis
    analyzer = PerformanceAnalyzer(results_dir)
    analyzer.run_analysis()

if __name__ == "__main__":
    main()