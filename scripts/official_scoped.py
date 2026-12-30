"""Inspected schedules whose section identity is essential to interpreting rows."""
import re
from urllib.parse import urlsplit

if __package__:
    from .official_dates import parse_date, parse_timestamp
    from .official_tables import Tree, Node
    from .official_identity import title_years
else:
    from official_dates import parse_date, parse_timestamp
    from official_tables import Tree, Node
    from official_identity import title_years


def text(node):
    return ' '.join(node.text().split())


def extract_scoped(html, url, conference):
    slug = conference.get('slug')
    sites = {'www': ('www2027.thewebconf.org', '/important-dates'),
             'acl': ('2027.aclweb.org', ''),
             's&p': ('sp2027.ieee-security.org', '/cfpapers.html'),
             'icde': ('icde2027.github.io', '/cf-research-papers.html'),
             'sigkdd': ('kdd2027.kdd.org', '/research-track-call-for-papers'),
             'sigir': ('sigir2027.org', '/pages/submit-tracks.html'),
             'rtss': ('2026.rtss.org', '/submissions/dates'),
             'sigmod': ('2027.sigmod.org', '/calls_papers_important_dates.shtml'),
             'aaai': ('aaai.org', '/conference/aaai/aaai-27')}
    parsed = urlsplit(url)
    web_research = slug == 'www' and parsed.path.rstrip('/') == '/research-track-papers'
    if web_research:
        sites['www'] = ('www2027.thewebconf.org', '/research-track-papers')
    if slug not in sites or (parsed.hostname, parsed.path.rstrip('/')) != sites[slug]:
        return None
    tree = Tree()
    tree.feed(html)
    nodes = list(tree.root.walk())
    headings = [(n.tag, text(n)) for n in nodes if n.tag in ('title', 'h1')]
    if slug == 'icde':
        return _icde(nodes)
    year = 2026 if slug == 'rtss' else 2027
    if title_years(headings, conference) != {str(year)}:
        return dict(candidates=[], review_reasons=['page title must identify the expected conference edition'])
    rows, policy, active = [], '', None
    policies = set()
    for n in nodes:
        value = text(n)
        if n.tag == 'p' and re.fullmatch(r'All deadlines are 11:59 PM (?:AoE\.|Anywhere on Earth \(AoE\) unless otherwise specified)', value, re.I):
            policy = '11:59 PM AoE'
        if slug == 'acl':
            if n.tag == 'p' and value == 'All deadlines are 11.59 pm UTC -12h (anywhere on earth).':
                policy = value
            if n.tag == 'tr':
                cells = [text(c) for c in n.children if isinstance(c, Node) and c.tag in ('td', 'th')]
                if len(cells) == 2:
                    field = {'ARR submission deadline': 'deadline', 'Notification of acceptance': 'notification'}.get(cells[0])
                    if field:
                        rows.append((str(year), None, field, ' '.join(cells)))
        elif slug == 's&p':
            if n.tag == 'p' and value == 'All deadlines are 23:59:59 AoE (UTC-12).':
                policy = value
            if n.tag in ('h2', 'h3', 'h4'):
                active = {'First deadline': '2027 Cycle 1', 'Second deadline': '2027 Cycle 2'}.get(value)
            if active and n.tag == 'li':
                field = {'Abstract registration deadline': 'abstract', 'Paper submission deadline': 'deadline',
                         'Acceptance notification': 'notification'}.get(value.partition(':')[0])
                if field:
                    rows.append((active, None, field, value))
        elif slug == 'rtss':
            if n.tag == 'p' and value == 'All deadlines are anywhere on Earth (AoE). All dates are for 2026.':
                policy = value
            if n.tag == 'tr':
                cells = [text(c) for c in n.children if isinstance(c, Node) and c.tag == 'td']
                if len(cells) != 4 or cells[2].strip('● ') != 'Main Conference':
                    continue
                field = {'Abstract Submission Deadline': 'abstract', 'Paper Submission Deadline': 'deadline',
                         'Notification': 'notification'}.get(cells[1])
                if field and re.fullmatch(r'[A-Za-z]+ \d{1,2}(?: \(firm\))?', cells[3]):
                    rows.append((str(year), None, field, f'{cells[1]}: {cells[3].removesuffix(" (firm)")} {year}'))
        elif slug == 'sigir':
            if n.tag == 'h3':
                active = value == 'Full Papers Track'
            if n.tag == 'p' and 'All deadlines are 11:59 pm AoE unless otherwise stated in the track call.' in value:
                policy = '11:59 pm AoE'
            if active and n.tag == 'div':
                cells = [text(c) for c in n.children if isinstance(c, Node) and c.tag in ('dt', 'dd')]
                if len(cells) == 2:
                    field = {'Full paper abstract submission': 'abstract', 'Full paper submission': 'deadline',
                             'Full paper notification': 'notification'}.get(cells[0])
                    if field:
                        rows.append((str(year), None, field, ' '.join(cells)))
        elif slug == 'sigkdd':
            if n.tag == 'h2':
                active = {'KDD 2027 Research Track: First Cycle': '2027 Research Cycle 1',
                          'KDD 2027 Research Track: Second Cycle': '2027 Research Cycle 2'}.get(value)
            if active and n.tag == 'p' and value == 'All deadlines are end-of-day in the Anywhere on Earth (AoE) time zone.':
                policies.add(active)
                policy = value
            if active and n.tag == 'li':
                field = {'Abstract Deadline': 'abstract', 'Paper Deadline': 'deadline',
                         'Notification': 'notification'}.get(value.partition(':')[0])
                if field:
                    rows.append((active, None, field, value))
        elif slug == 'aaai':
            if re.fullmatch('h[1-6]', n.tag):
                active = value == 'Main Conference Timetable for Authors'
            if active and n.tag == 'p':
                field = ('abstract' if 'Abstracts due' in value else
                         'deadline' if 'Full papers due' in value else
                         'notification' if 'Notification of final acceptance or rejection' in value else None)
                if field:
                    rows.append(('2027', None, field, value))
        elif web_research:
            if n.tag == 'p' and value == 'All submission deadlines are end-of-day in Anywhere on Earth (AoE) time zone.':
                policy = value
            if n.tag in ('h2', 'h3', 'h4'):
                active = {'Long Papers': 'Full Paper (Research & Industry)', 'Short Papers': 'Short Paper'}.get(value)
            if active and n.tag == 'tr':
                cells = [text(c) for c in n.children if isinstance(c, Node) and c.tag in ('td', 'th')]
                if len(cells) == 2:
                    field = {'Abstract Submission Deadline': 'abstract', 'Full Paper Submission Deadline': 'deadline',
                             'Notification': 'notification'}.get(cells[0])
                    if field:
                        rows.append((str(year), active, field, ' '.join(cells)))
        elif slug == 'www':
            if re.fullmatch('h[1-6]', n.tag):
                active = value == 'Research & Industry Track Papers'
            if active and n.tag == 'tr':
                cells = [text(c) for c in n.children if isinstance(c, Node) and c.tag in ('td', 'th')]
                if len(cells) != 2:
                    continue
                field = {'Abstract Submission': 'abstract', 'Paper Submission': 'deadline', 'Notification': 'notification'}.get(cells[0])
                if field:
                    rows.append(('2027', None, field, ' '.join(cells)))
        else:
            # Section labels are strong/i elements inside p, followed by a ul.
            # Walk order preserves the label before its rows even in invalid p/ul HTML.
            if n.tag == 'h2':
                active = None
            if n.tag in ('i', 'strong'):
                research = re.fullmatch(r'Research paper submission round ([1-4])', value, re.I)
                pods = re.fullmatch(r'PODS submission cycle ([12])', value, re.I)
                if research:
                    active = ('Research Round ' + research[1], 'Research Paper')
                elif pods:
                    active = ('PODS Cycle ' + pods[1], 'PODS Paper')
                elif re.search(r'Industrial|Demonstration|Tutorial|Workshop', value, re.I):
                    active = None
            if n.tag == 'li' and active:
                if re.search(r'revised paper|revision submission|final notification|feedback|camera.ready', value, re.I):
                    continue
                field = ('abstract' if re.search(r'Abstract Submission', value, re.I) else
                         'deadline' if re.search(r'(?:Full )?Paper Submission', value, re.I) else
                         'notification' if re.search(r'Initial notification|Notification of accept/reject/revision', value, re.I) else None)
                if field:
                    rows.append((*active, field, value))
    candidates, reasons = [], []
    if (slug in ('sigir', 'rtss', 'acl', 's&p') or web_research) and not policy:
        return dict(candidates=[], review_reasons=['missing explicit main-track year/timezone policy'])
    if slug == 'sigkdd' and len(policies) != 2:
        return dict(candidates=[], review_reasons=['missing per-cycle deadline policy'])
    for cycle, track, field, evidence in rows:
        date = parse_date(evidence)
        value = date if field == 'notification' else parse_timestamp(evidence + ' ' + policy, date)
        reason = None
        if '[deleted content]' in evidence or re.search(r'\bTBD|tentative\b', evidence, re.I):
            reason = 'date contains revised or tentative content'
        elif not date or int(date[:4]) not in (year - 1, year):
            reason = 'date lacks one valid explicit date for this edition'
        elif not value:
            reason = 'date lacks explicit time and timezone'
        candidates.append(dict(year=year, cycle_name=cycle, track_name=track, field=field,
                               value=value, date=date, evidence=f'{cycle}: {evidence}' + (f' [{policy}]' if policy else ''),
                               applicable=reason is None, reason=reason))
    expected = {(str(year), None)}
    if slug == 'sigmod':
        expected = {(f'Research Round {i}', 'Research Paper') for i in range(1, 5)}
        expected.update((f'PODS Cycle {i}', 'PODS Paper') for i in (1, 2))
    elif slug == 'sigkdd':
        expected = {(f'2027 Research Cycle {i}', None) for i in (1, 2)}
    elif slug == 's&p':
        expected = {('2027 Cycle 1', None), ('2027 Cycle 2', None)}
    elif web_research:
        expected = {('2027', 'Full Paper (Research & Industry)'), ('2027', 'Short Paper')}
    required = ('deadline', 'notification') if slug == 'acl' else ('abstract', 'deadline', 'notification')
    for cycle, track in expected:
        for field in required:
            if sum(c['cycle_name'] == cycle and c['track_name'] == track and c['field'] == field for c in candidates) != 1:
                reasons.append(f'{cycle}: expected one {field} in its official section')
    return dict(candidates=candidates, review_reasons=reasons)


def _icde(nodes):
    """The research call specifies Pacific civil time and approximate decisions."""
    from datetime import datetime
    from zoneinfo import ZoneInfo

    titles = [text(n) for n in nodes if n.tag == 'h2']
    policies = [text(n) for n in nodes if n.tag == 'p' and 'All deadlines' in text(n)]
    if titles != ['ICDE 2027 Call for Research Papers'] or policies != ['All deadlines are 5:00PM Pacific Time.']:
        return dict(candidates=[], review_reasons=['ICDE research edition or time policy changed'])
    rows = [[text(c) for c in n.children if isinstance(c, Node) and c.tag in ('td', 'th')]
            for n in nodes if n.tag == 'tr']
    if (len(rows) < 2 or rows[0] != ['', 'First Round', 'Second Round']
            or len(rows[1]) != 3 or rows[1][0] != 'Submission due'
            or sum(row[:1] == ['Submission due'] for row in rows) != 1):
        return dict(candidates=[], review_reasons=['ICDE research rounds are ambiguous'])
    candidates = []
    for label, raw in zip(rows[0][1:], rows[1][1:]):
        date = parse_date(raw)
        if not date or not re.fullmatch(r'[a-z]+ \d{1,2}, 202[67]', raw, re.I):
            return dict(candidates=[], review_reasons=['ICDE submission date is ambiguous'])
        instant = datetime.fromisoformat(date).replace(hour=17, tzinfo=ZoneInfo('America/Los_Angeles'))
        candidates.append(dict(year=2027, cycle_name='2027 ' + label, track_name=None,
                               field='deadline', date=date, value=instant.isoformat(),
                               evidence=f'{label}: Submission due {raw} [{policies[0]}]',
                               applicable=True, reason=None))
    return dict(candidates=candidates, review_reasons=[])
