import {execFileSync} from 'node:child_process';
import {writeFileSync} from 'node:fs';

const login=process.argv[2];
if(!/^[a-zA-Z0-9][a-zA-Z0-9-]{0,38}$/.test(login))throw Error('Expected a GitHub login');
const until=new Date().toISOString();
const since=new Date(Date.now()-7*86400000).toISOString();
const query=`query($login:String!, $q:String!, $until:DateTime!) {
  user(login:$login) { contributionsCollection(to:$until) {
    contributionCalendar { weeks { contributionDays { date contributionCount } } }
  } }
  search(query:$q,type:ISSUE) { issueCount }
}`;
const response=JSON.parse(execFileSync('gh',['api','graphql','-f','query='+query,'-f','login='+login,
  '-f','until='+until,'-f','q=is:public is:pr is:merged author:'+login+' merged:>='+since],{encoding:'utf8'}));
if(response.errors)throw Error('GitHub query failed');
const data=response.data;
const days=data.user.contributionsCollection.contributionCalendar.weeks.flatMap(w=>w.contributionDays)
  .filter(d=>d.date<=until.slice(0,10)).map(d=>d.contributionCount);
const total=days.slice(-7).reduce((a,b)=>a+b,0);
if(!days.at(-1))days.pop();
let streak=0;
while(days.pop()>0)streak++;
const merged=data.search.issueCount;
const coils=Array.from({length:12},(_,i)=>`<g transform="rotate(${i*30})"><rect x="-8" y="-75" width="16" height="26" rx="3" fill="url(#copper)"/><path d="M-8 -70h16m-16 5h16m-16 5h16m-16 5h16" stroke="#492718"/></g>`).join('');
const bolts=Array.from({length:Math.min(streak,12)},(_,i)=>`<path transform="rotate(${i*137.5})" d="M0 -24l6 -8 -8 1 5 -17" stroke="#fff" stroke-width="2" fill="none"/>`).join('');
const stats=[[total,'contributions · 7 days'],[streak,'day streak'],[merged,'merged PRs · 7 days']];
writeFileSync(process.argv[3]||'activity.svg',`<svg xmlns="http://www.w3.org/2000/svg" width="500" height="210" viewBox="0 0 500 210" role="img" aria-labelledby="title">
<title id="title">@${login} · ${stats.map(([n,s])=>n+' '+s).join(' · ')}</title>
<defs>
<linearGradient id="copper"><stop stop-color="#76412b"/><stop offset=".5" stop-color="#ffca90"/><stop offset="1" stop-color="#8b4932"/></linearGradient>
<radialGradient id="light"><stop stop-color="white"/><stop offset=".35" stop-color="#a7ffff"/><stop offset=".7" stop-color="#19ceff" stop-opacity=".56"/><stop offset="1" stop-color="#19ceff" stop-opacity="0"/></radialGradient>
<style>@media(prefers-reduced-motion:no-preference){.charge{animation:charge 2s infinite}}@keyframes charge{from{transform:scale(.42)}to{transform:scale(1);opacity:0}}</style>
</defs>
<rect width="500" height="210" rx="16" fill="#08131e"/>
<g transform="translate(103 105)">
<circle r="80" stroke="#546c80" stroke-width="6" fill="#101f31"/>
<circle r="61" fill="none" stroke="#5cdfff" stroke-width="14" opacity="${.2+Math.min(total/50,.8)}"/>
${coils}
<circle r="70" fill="url(#light)" opacity="${.35+Math.min(total/45,.65)}"/>
<circle r="27" fill="none" stroke="#c9faff" stroke-width="3"/>
${bolts}
${merged?'<circle class="charge" r="88" stroke="#79fff8" stroke-width="3" fill="none"/>':''}
</g>
<g font-family="monospace" fill="#e8f5ff">
<text x="211" y="36" font-size="13" fill="#73edff" ${login.length>29?'textLength="270" lengthAdjust="spacingAndGlyphs"':''}>@${login}</text>
${stats.map(([n,s],i)=>`<text x="211" y="${75+i*36}" font-size="20">${n}<tspan x="282" fill="#abc7dc" font-size="14">${s}</tspan></text>`).join('')}
<text x="211" y="184" font-size="12" fill="#73edff">ARC REACTOR CORE · ${until.slice(0,10)}</text>
</g></svg>\n`);
