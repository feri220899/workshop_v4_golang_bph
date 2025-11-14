-- Add up migration script here
create table if not exists saldo_pegawai (
    id serial primary key,
    id_pegawai int not null,
    pemasukan numeric(15,2) default 0,
    pengeluaran numeric(15,2) default 0,
    foreign key (id_pegawai) references pegawai(id)
);