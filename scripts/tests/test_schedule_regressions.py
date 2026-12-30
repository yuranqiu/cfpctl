"""Regression cases from the December 2026 official-site audit."""
import unittest

from scripts.official_dates import parse_date, parse_timestamp
from scripts.official_scoped import extract_scoped
from scripts.researchr_adapter import extract_researchr
from scripts.scrape_cfp import collect_conference
from scripts.update_official import merge_result


def table(rows):
    return '<table>' + ''.join('<tr>' + ''.join(f'<td>{v}</td>' for v in row)
                               + '</tr>' for row in rows) + '</table>'


class ScheduleTests(unittest.TestCase):
    def test_explicit_time_and_date_boundaries(self):
        self.assertEqual(parse_date('February 26,2027'), '2027-02-26')
        self.assertIsNone(parse_date('February 262027'))
        self.assertEqual(parse_timestamp('11:59 PM EDT', '2026-04-07'), '2026-04-07T23:59:00-04:00')
        self.assertIsNone(parse_timestamp('11:59 PM EDT AoE', '2026-04-07'))

    def test_empty_style_attribute_and_deleted_dates(self):
        conf = {'slug': 'cikm', 'homepage': 'https://cikm.example.org/'}
        for markup in ('<strike>May 5, 2026</strike>', '<span style="text-decoration:line-through">May 5, 2026</span>'):
            html = '<title>CIKM 2026</title><p style>Paper deadline: ' + markup + ' AoE</p>'
            result = collect_conference(conf, lambda _: html)
            self.assertEqual(result['status'], 'review')

    def test_dsn_uses_research_track(self):
        home = 'https://dsn2027-berlin.github.io/'
        conf = {'slug': 'dsn', 'homepage': home}
        result = collect_conference(conf, lambda _: '<h1>DSN 2027</h1><p>Paper deadline: Dec 2, 2026 AoE</p>')
        self.assertEqual(result['source_url'], home + 'call-for-contributions/')
        conf['cfp'] = home + 'disrupt/'
        result = collect_conference(conf, lambda _: '<h1>DSN 2027</h1><p>Paper deadline: Feb 1, 2027 AoE</p>')
        self.assertEqual(result['status'], 'review')
        self.assertFalse(result['candidates'])

    def test_rtss_uses_firm_schedule_and_explicit_year(self):
        rows = [('', 'Abstract Submission Deadline', 'Main Conference', 'May 21 (firm)'),
                ('', 'Paper Submission Deadline', 'Main Conference', 'May 26 (firm)'),
                ('', 'Notification', 'Main Conference', 'July 25'),
                ('', 'Paper Submission Deadline', 'Workshop', 'May 15')]
        host = 'https://2026.rtss.org/submissions/dates/'
        html = '<title>RTSS 2026</title><p>All deadlines are anywhere on Earth (AoE). All dates are for 2026.</p>' + table(rows)
        result = extract_scoped(html, host, {'slug': 'rtss'})
        self.assertEqual([c['date'] for c in result['candidates']], ['2026-05-21', '2026-05-26', '2026-07-25'])
        self.assertTrue(extract_scoped(html.replace('for 2026', 'for 2027'), host, {'slug': 'rtss'})['review_reasons'])

    def test_icde_rounds_use_pacific_daylight_and_standard_time(self):
        url = 'https://icde2027.github.io/cf-research-papers.html'
        html = ('<h2>ICDE 2027 Call for Research Papers</h2><p>All deadlines are 5:00PM Pacific Time.</p>'
                + table([('', 'First Round', 'Second Round'), ('Submission due', 'June 11, 2026', 'November 11, 2026')]))
        result = extract_scoped(html, url, {'slug': 'icde'})
        self.assertEqual([c['value'] for c in result['candidates']],
                         ['2026-06-11T17:00:00-07:00', '2026-11-11T17:00:00-08:00'])
        for changed in (html.replace('Second Round', 'Workshop'), html.replace('Pacific Time', 'local time')):
            self.assertTrue(extract_scoped(changed, url, {'slug': 'icde'})['review_reasons'])

    def test_arr_commitment_is_not_a_submission(self):
        html = ('<title>ACL 2027</title><p>All deadlines are 11.59 pm UTC -12h (anywhere on earth).</p>'
                + table([('ARR submission deadline', 'January 4, 2027'), ('Commitment deadline', 'March 15, 2027'),
                         ('Notification of acceptance', 'May 7, 2027')]))
        result = extract_scoped(html, 'https://2027.aclweb.org/', {'slug': 'acl'})
        self.assertEqual([c['value'] for c in result['candidates']], ['2027-01-04T23:59:00-12:00', '2027-05-07'])

    def test_cvf_main_track_and_enrollment(self):
        conf = {'slug': 'cvpr', 'homepage': 'https://cvpr.thecvf.com/Conferences/2027/CallForPapers',
                'cycles': [{'name': '2027', 'tracks': [{'name': 'Main Conference'}, {'name': 'Workshops'}]}]}
        html = '<h1>CVPR 2027</h1>' + table([('Submission Deadline*', 'Nov 16, 2026 AOE'),
                ('Paper Enrollment Deadline*', 'Nov 10, 2026 AOE'), ('Final Decisions', 'Feb 25, 2027 AOE')])
        result = collect_conference(conf, lambda _: html)
        updated, changes, reasons = merge_result(conf, result)
        self.assertFalse(reasons)
        self.assertEqual(len(changes), 3)
        self.assertEqual(updated['cycles'][0]['tracks'][1], {'name': 'Workshops'})
        self.assertEqual(updated['cycles'][0]['tracks'][0]['notification'], '2027-02-25')

    def test_researchr_prefers_own_dates_and_rejects_mismatched_edition(self):
        host = 'https://conf.researchr.org'
        conf = {'slug': 'icse', 'homepage': host + '/home/icse-2027',
                'cycles': [{'name': '2027', 'tracks': [{'name': 'Research Track'}]}]}
        dates = '<title>ICSE 2027</title>' + table([('When', 'Track', 'What'),
                ('June 30, 2026 AoE', 'Research Track', 'Submission'),
                ('October 20, 2026', 'Research Track', 'Notification')])
        pages = {conf['homepage']: '<title>ICSE 2027</title><a href="/track/cain-2027/call-for-papers">Call for Papers</a>'
                                   '<a href="/dates/icse-2027">Dates</a>', host + '/dates/icse-2027': dates}
        result = collect_conference(conf, pages.__getitem__)
        self.assertEqual(result['status'], 'ok')
        self.assertEqual(result['source_url'], host + '/dates/icse-2027')
        self.assertTrue(extract_researchr(dates, host + '/dates/icse-2028', conf)['review_reasons'])
        revised = dates + '<p>We are extending the submission deadline.</p>'
        self.assertTrue(extract_researchr(revised, host + '/dates/icse-2027', conf)['review_reasons'])

    def test_missing_track_rolls_back_other_observations(self):
        conf = {'slug': 'test', 'cycles': [{'name': '2027', 'deadline': '2027-01-20T12:00:00Z'}]}
        row = dict(year=2027, field='deadline', applicable=True, value='2027-01-15T12:00:00Z', evidence='January 15, 2027 noon UTC')
        result = dict(source_url='https://example.org/', candidates=[row, dict(row, track_name='Other')])
        updated, changes, reviews = merge_result(conf, result)
        self.assertTrue(reviews)
        self.assertFalse(changes)
        self.assertEqual(updated, conf)

    def test_kdd_requires_policy_in_each_section(self):
        host = 'https://kdd2027.kdd.org/research-track-call-for-papers/'
        body = ('<h2>KDD 2027 Research Track: {} Cycle</h2><li>Abstract Deadline: January 18, 2027</li>'
                '<li>Paper Deadline: January 25, 2027</li><li>Notification: May 3, 2027</li>')
        policy = '<p>All deadlines are end-of-day in the Anywhere on Earth (AoE) time zone.</p>'
        html = '<title>KDD 2027</title>' + body.format('First') + policy + body.format('Second')
        self.assertTrue(extract_scoped(html, host, {'slug': 'sigkdd'})['review_reasons'])
        rows = extract_scoped(html + policy, host, {'slug': 'sigkdd'})['candidates']
        self.assertEqual({r['cycle_name'] for r in rows}, {'2027 Research Cycle 1', '2027 Research Cycle 2'})
