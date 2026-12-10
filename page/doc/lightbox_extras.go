package doc

// The page extras that ride in the generator's inline script next to the lightbox: copy buttons
// and the expand-all button. Hand-built pages get only the lightbox (LightboxTag), not these.
const pageExtrasJS = `(function(){
function copyTo(v,cb){function ok(){cb()}if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(v).then(ok,ok)}else{var a=document.createElement('textarea');a.value=v;document.body.appendChild(a);a.select();try{document.execCommand('copy')}catch(_){}a.remove();ok()}}
document.addEventListener('click',function(e){
 var b=e.target.closest&&e.target.closest('.rbtn');if(!b)return;
 if(!b.hasAttribute('data-copy'))return;
 var v=b.getAttribute('data-copy'),t=b.textContent;copyTo(v,function(){b.classList.add('done');b.textContent='Copied: '+v.trim().split('\n').pop();setTimeout(function(){b.textContent=t;b.classList.remove('done')},1800)});
});
})();
(function(){var ds=[].slice.call(document.querySelectorAll('details')).filter(function(d){return !d.closest('.lb')});if(ds.length<2)return;var b=document.createElement('button');b.type='button';b.className='xall';function lbl(){var anyClosed=ds.some(function(d){return !d.open});b.textContent=anyClosed?'Expand all':'Collapse all'}b.addEventListener('click',function(){var open=ds.some(function(d){return !d.open});ds.forEach(function(d){d.open=open});lbl()});ds.forEach(function(d){d.addEventListener('toggle',lbl)});lbl();var h=document.querySelector('header')||document.body.firstElementChild;if(h&&h.parentNode){h.parentNode.insertBefore(b,h.nextSibling)}else{document.body.insertBefore(b,document.body.firstChild)}})();
`
